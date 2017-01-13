# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import json
import os
import pickle
import re
import sys
import urllib2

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
from handlers import handlers_util
from libs import time_util
from model.wf_analysis import WfAnalysis
from pipeline_utils.appengine_third_party_pipeline_python_src_pipeline \
    import pipeline as pipeline
from waterfall import swarming_util


NOW = time_util.GetUTCNow()
START_DATE, END_DATE = NOW - datetime.timedelta(days=30), NOW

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


def _FetchAnalyses(start_date, end_date):
  analyses_query = WfAnalysis.query(
      WfAnalysis.build_start_time >= start_date,
      WfAnalysis.build_start_time < end_date)

  return _BigFetch(analyses_query)


def _GetPickleFilePath():
  findit_tmp_dir = os.environ.get('TMP_DIR', os.getcwd())
  return os.path.join(findit_tmp_dir, 'analyses.pickle')


def _SaveAnalyses(analyses):
  pickled_analyses = pickle.dumps(analyses)
  with open(_GetPickleFilePath(), 'w') as f:
    f.write(pickled_analyses)


def _LoadAnalyses():
  with open(_GetPickleFilePath(), 'r') as f:
    pickled_analyses = f.read()
  print 'Loading pickled analyses...'
  analyses = pickle.loads(pickled_analyses)
  times = [x.build_start_time for x in analyses
           if hasattr(x, 'build_start_time')]
  print 'Loaded pickled analyses.\n'
  return analyses, min(times), max(times)


def _GetTimesFromPipeline(pid):
  result = {}
  status_tree = pipeline.get_status_tree(pid)
  for child_pid, child_status in status_tree.get('pipelines', {}).iteritems():
    cls = child_status['classPath']
    start = child_status.get('startTimeMs')
    end = child_status.get('endTimeMs')
    if start and end:
      assert not (cls + '.start') in result.keys()
      result[cls + '.start'] = start
      result[cls + '.end'] = end
  return result


def _GetTimes(a):
  """Obtains times of interest from a WfAnalysis instance."""
  pipeline_root = re.search(r'(?<=root\=)[^&]*',
                            a.pipeline_status_path).group(0)
  tryjobs_times = {}
  step_to_tryjobs = handlers_util.GetAllTryJobResults(
      a.master_name, a.builder_name, a.build_number, True)
  for step in step_to_tryjobs.keys():
    this_tryjobs = step_to_tryjobs[step]['try_jobs']
    for job in this_tryjobs:
      #step?
      if job.get('try_job_url'):
        tryjobs_times.setdefault(step, {})
        times = _GetTimesFromBuildbot(job['try_job_url'])
        tryjobs_times[step].update(times)
      if job.get('task_url'):
        tryjobs_times.setdefault(step, {})
        times = _GetTimesFromSwarming(job['task_url'])
        tryjobs_times[step].update(times)

  result = {
      'build_start_time':
      a.build_start_time,
      'request_time':
      a.request_time,
      'start_time':
      a.start_time,
      'end_time':
      a.end_time,
      'updated_time':
      a.updated_time,
      'result_status':
      a.result_status,
  }
  result.update(tryjobs_times)
  result.update(_GetTimesFromPipeline(pipeline_root))
  return result


def _GetTimesFromBuildbot(url):
  result = {}
  json_url = url.replace('/builders/', '/json/builders/')
  data = json.load(urllib2.urlopen(json_url))
  for step in data['steps']:
    if 'name' in step and 'times' in step:
      result[step['name'] + '.start'] = step['times'][0]
      result[step['name'] + '.end'] = step['times'][1]
  return result


def _GetTimesFromSwarming(url):
  results = {}
  task_id = url.split('/')[-1]
  task_result, _ = swarming_util.GetSwarmingTaskResultById(task_id,
                                                        CLIENT_SINGLETON)
  for k in task_result.keys():
    if k.endswith('_ts'):
      results[k] = task_result[k]
  return results


def main():
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  try:
    all_analyses, stored_start, stored_end = _LoadAnalyses()
  except IOError:
    all_analyses = _FetchAnalyses(START_DATE, END_DATE)
    _SaveAnalyses(all_analyses)
  else:
    if stored_start > START_DATE:
      all_analyses = _FetchAnalyses(START_DATE, stored_start) + all_analyses
    if END_DATE > stored_end:
      all_analyses += _FetchAnalyses(stored_end, END_DATE)
    _SaveAnalyses(all_analyses)
  for a in all_analyses:
    print json.dumps(_GetTimes(a), indent=4)


if __name__ == '__main__':
  main()
