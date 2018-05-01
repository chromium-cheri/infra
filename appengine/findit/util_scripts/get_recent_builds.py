#!/usr/bin/env python
#
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Script to get compile failure stats off of the main waterfall"""

import base64
import gzip
import httplib
import io
import json
import logging
from optparse import OptionParser
import sys
import threading
import time

HOST = 'luci-milo.appspot.com'

# Expected usage is to redirect stdout to a .json file, thus logging to stderr.
logging.basicConfig(level=logging.INFO)

# Global to store some of the results of calling GetCompressedMasterJSON, as we
# don't want to call it more than needed
masters = {}

# Global to store an optional auth_token that needs to be used in every request
# if present.
auth_token = None


def get_master_data(master):
  """Get the data about one master, using the GetCompressedMasterJSON API"""
  logging.info('Requesting compressed master data for %s' % master)
  req = {
      'name': master,
      'exclude_deprecated': True,
  }
  endpoint = '/prpc/milo.Buildbot/GetCompressedMasterJSON'
  headers = get_headers()
  payload = json.dumps(req)
  cx = httplib.HTTPSConnection(HOST)
  cx.request('POST', endpoint, payload, headers)
  resp = cx.getresponse()
  if resp.status != 200:
    raise Exception('%s, %s' % (resp.status, resp.reason))
  return decode_response(resp.read())


def decode_response(raw_data):
  """Decode the contents of the 'data' field in the response.

  Strip xsrf lead -> dejson -> deBase64 -> deGzip(if needed).

  Args:
    resp: an httplib.HTTPResponse object.

  Returns:
    Hopefully a python dict or list with the requested information.
  """
  try:
    r = json.loads(raw_data[5:])  # Discard xsrf lead.
  except ValueError, ve:
    logging.exception(ve)
    return {}
  compressed_data = r['data']
  data_bytes = base64.b64decode(compressed_data)
  data_json = '{}'
  logging.debug('Decoded %d bytes of data' % len(data_bytes))
  if data_bytes[0] == '{':
    return json.loads(data_bytes)
  else:
    logging.debug('data starts with %s, maybe gzipped' % data_bytes[:10])
  with io.BytesIO(data_bytes) as f:
    with gzip.GzipFile(fileobj=f) as gf:
      data_json = gf.read()
  logging.debug('%d bytes uncompressed' % len(data_json))
  return json.loads(data_json)


def get_headers():
  """Make the http headers needed to talk to the milo api.

  If an auth token is set, include that as well.
  """
  headers = {
      'Content-Type': 'application/json',
      'Accept': 'application/json',
  }
  if auth_token:
    headers['Authorization'] = 'Bearer %s' % auth_token
  return headers


def get_latest_build(master, builder_name):
  """Get the latest build number of a builder

  Cache the responses from get_master_data, cause they slowww.
  """
  if master not in masters:
    master_data = get_master_data(master)
    masters[master] = {}
    for builder, builder_data in master_data.get('builders', {}).iteritems():
      builds = builder_data.get('cachedBuilds')
      if builds:
        masters[master][builder] = int(builds[0])
  return masters[master].get(builder_name)


def get_relevant_build_details(b):
  """Extract from build info: times, buildnumber and result code."""
  buildnumber = 0
  for p in b.get('properties') or []:
    name, value, _source = p
    if name == 'buildnumber':
      buildnumber = value
      break
  compile_result = None
  for s in b.get('steps') or []:
    if s.get('name') != 'compile':
      continue
    compile_result = s.get('results')
    while isinstance(compile_result, list):
      compile_result = compile_result[0]
    break
  return b.get('times'), buildnumber, compile_result


def get_recent_builds(builders, builds, threads, delay):
  """Retrieve data about the most recent X builds for each builder.

  Return their result code, start and end times, and build number. Use a custom
  threadpool to perform the work efficiently.

  The results are not likely to be in any particular order, hence the build
  number is part of the result.

  If any of the requests fail, keeps going.

  Args:
    builders: a list of strings each of which matches the pattern master/builder
      where master is a string like 'chromium.linux' and builder something like
      'Linux Builder (dbg)'
    builds: an int, how may builds to go back from the most recent one. e.g. if
      the most recent build is 100 and builds is set to 5, data will be
      retrieved for builds 100, 99, 98, 97 and 96.
    threads: an int, how many worker threads should the pool have, tweak to
      parallelize requests.
    delay: a float, how many seconds each thread sleeps between requests.

  Returns:
    A map that maps builder name to a list of data entries for its N most recent
    builds.
  """

  all_results = {}
  endpoint = '/prpc/milo.Buildbot/GetBuildbotBuildJSON'
  headers = get_headers()
  results = []
  for i, builder in enumerate(builders):
    logging.info('Processing builder %d of %d' % (i + 1, len(builders)))
    master, builder_name = [p.strip() for p in builder.split('/')]
    latest_build = get_latest_build(master, builder_name)
    reqs = []
    for i in range(min(builds, latest_build)):
      reqs.append((endpoint,
                   json.dumps({
                       'master': master,
                       'builder': builder_name,
                       'buildNum': latest_build - i,
                       'exclude_deprecated': True,
                   }), headers))
    results = MiloQuerierPool(threads, reqs, delay,
                              get_relevant_build_details).get_results()
    all_results[builder] = results
  return json.dumps(all_results, indent=1)


class MiloQuerierPool(object):
  """Custom threadpool object

  Starts an arbitrary number of threads to perform a number of http post
  requests, and optionally process the results with a custom callable.

  The calls are restricted to the same host.
  """

  def __init__(self, count, reqs, delay, process_fn=lambda (x): x):
    self._lock = threading.Lock()
    self._workers = []
    self._connections = []
    self._results = []
    self._reqs = reqs
    self._delay = delay
    self._process_fn = process_fn
    for i in range(count):
      with self._lock:
        self._connections.append(httplib.HTTPSConnection(HOST))
        self._workers.append(threading.Thread(name='w%d' % i, target=self._run))
        self._workers[-1].daemon = True
        self._workers[-1].start()

  def _run(self):
    """Entry point for the threads.

    Performs an http POST to the endpoint specified by one entry in _reqs, as
    as the corresponding payload and headers.

    Thre result of the request is decoded by decode_response and stored along
    with the status code and reason into _results.
    """
    cx = self._connections[self._workers.index(threading.current_thread())]
    while self._reqs:
      with self._lock:
        req = self._reqs.pop() if self._reqs else None
      if req:
        endpoint, payload, headers = req
        cx.request('POST', endpoint, payload, headers)
        response = cx.getresponse()
        raw_data = response.read()
        if response.status == 200:
          processed = self._process_fn(decode_response(raw_data))
        else:
          processed = {}
        result = (response.status, response.reason, processed)
        with self._lock:
          self._results.append(result)
        time.sleep(self._delay)
      else:
        break
    cx.close()
    return

  def get_results(self):
    """Wait for the worker threads to die and return results.

    The threads will die when there are no more entries in _reqs. But if after
    60 seconds there is no progress being made (e.g. because a thread is stuck)
    stop waiting and return the available results instead
    """
    timeout = 60
    while True:
      live_count = len(threading.enumerate())
      job_count = len(self._reqs)
      results_count = len(self._results)
      logging.info('%d threads alive, %d jobs in queue, %d results available' %
                   (live_count, job_count, results_count))
      for w in self._workers:
        w.join(5)
        if w.is_alive():
          # There is at least one active worker.
          if results_count == len(self._results):
            # No progress has been made between cycles, decrement the timeout.
            timeout -= 5
          else:
            # Some progress was made, reset the timeout.
            timeout = 60
          if timeout > 0:
            break  # out of the for, into the while true.
          else:
            logging.warning(
                'At least one worker got stuck for over a minute, '
                'not wating any longer.'
            )
            return self._results
      else:
        # All workers are done.
        logging.info('Done!')
        break
    return self._results


def get_args():
  parser = OptionParser()
  parser.add_option(
      '-t',
      '--threads',
      type='int',
      default=10,
      help='How many concurrrent threads to use to query milo')
  parser.add_option(
      '-b',
      '--builds',
      type='int',
      default=100,
      help='How many builds to go back to get results, '
      'starting at the latest one')
  parser.add_option(
      '-d',
      '--delay',
      type='float',
      default=0.2,
      help='How many seconds to wait between calls for a given '
      'worker thread')
  parser.add_option(
      '-a',
      '--auth_token',
      type='string',
      default=None,
      help='An authorization token if needed to query milo')
  return parser.parse_args()


def main():
  global auth_token
  options, builders = get_args()
  if options.auth_token:
    auth_token = options.auth_token
  print(get_recent_builds(builders, options.builds, options.threads,
                          options.delay))
  return 0


if __name__ == '__main__':
  sys.exit(main())
