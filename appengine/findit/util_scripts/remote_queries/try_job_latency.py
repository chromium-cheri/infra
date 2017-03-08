# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import os
import optparse
import pickle
import Queue
import re
import sys
import time
from threading import Thread

import numpy

_APPENGINE_SDK_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir,
                                  os.path.pardir, os.path.pardir,
                                  os.path.pardir, os.path.pardir,
                                  'google_appengine')
sys.path.insert(1, _APPENGINE_SDK_DIR)
from google.appengine.ext import ndb

_REMOTE_API_DIR = os.path.join(os.path.dirname(__file__), os.path.pardir)
sys.path.insert(1, _REMOTE_API_DIR)
import remote_api

from gae_libs.http.http_client_appengine import HttpClientAppengine
from libs import time_util
from model.wf_try_job_data import WfTryJobData

_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
sys.path.insert(0, _THIRD_PARTY_DIR)



# If more than 1199 entities are requested at once, the ndb query.fetch_page()
# operation will stall.
MAX_ENTITIES_PER_REQUEST = 1199
CLIENT_SINGLETON = HttpClientAppengine()

def _BigFetch(query, page_size=MAX_ENTITIES_PER_REQUEST):
  print 'Please wait. Fetching results at a rate of ~400 records per second...'
  cursor = None
  is_more = True
  big_results = []

  while is_more:
    results, cursor, is_more = query.fetch_page(page_size, start_cursor=cursor)
    big_results.extend(results)

  print 'Finished fetching results.'
  return big_results


def _FetchTryJobData(start_date, end_date):
  try_job_query = WfTryJobData.query(
      WfTryJobData.request_time >= start_date,
      WfTryJobData.request_time < end_date)

  return _BigFetch(try_job_query)


def main():
  parser = optparse.OptionParser()
  parser.add_option('-b', '--before_date', help='A date in format YYYY-mm-dd')
  parser.add_option('-a', '--after_date', help='A date in format YYYY-mm-dd')
  parser.add_option('--csv', action='store_true', help='Display raw data')
  parser.add_option('-d', '--days_back', help='Number of days before today to '
                    'query. Overrides both -a and -b')
  options, _ = parser.parse_args()
  if options.before_date and not options.days_back:
    options.before_date = datetime.strptime('%Y-%m-%d', options.before_date)
  else:
    options.before_date = time_util.GetUTCNow()

  if options.after_date and not options.days_back:
    options.after_date = datetime.strptime('%Y-%m-%d', options.after_date)
  else:
    options.after_date = options.before_date - datetime.timedelta(days=int(
        options.days_back or 30))

  remote_api.EnableRemoteApi(app_id='findit-for-me')
  jobs_data = _FetchTryJobData(options.after_date, options.before_date)

  individual_latencies = [(x.start_time - x.request_time).total_seconds()
                          for x in jobs_data]
  stats = {
      'n': len(individual_latencies),
      'median': numpy.percentile(individual_latencies, 50),
      '90p': numpy.percentile(individual_latencies, 90),
      'average': numpy.average(individual_latencies),
      'min': min(individual_latencies),
      'max': max(individual_latencies),
  }
  if options.csv:
    print ','.join(['%f' % x for x in individual_latencies])
  else:
    print json.dumps(stats, indent=4)


if __name__ == '__main__':
  main()
