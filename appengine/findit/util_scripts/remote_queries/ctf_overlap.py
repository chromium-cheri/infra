import os
import sys
import datetime
import copy

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from local_libs import remote_api

from google.appengine.ext import ndb
from model.wf_swarming_task import WfSwarmingTask
from model.flake.flake_analysis_request import FlakeAnalysisRequest

remote_api.EnableRemoteApi(app_id='findit-for-me')

start = datetime.datetime(2017, 5, 1)
end = datetime.datetime(2017, 8, 27)


def get_timestamped_requests():
  flake_reports = {}  # maps from CQ flaky test name to a list of report times.
  root_model = FlakeAnalysisRequest._GetRootModel()

  more = True
  cursor = None
  while more:
    # Get the keys of latest version of FlakeAnalysisRequest for the same test.
    results, cursor, more = root_model.query().fetch_page(
        500, start_cursor=cursor)
    print 'Processing %d records' % len(results)
    keys = []
    for result in results:
      version = result.current
      key = ndb.Key(FlakeAnalysisRequest, version, parent=result.key)
      keys.append(key)

    # Read effective records.
    flakes = ndb.get_multi(keys)
    count = 0
    for flake in flakes:
      if flake.is_step:
        continue
      cq_steps = [s for s in flake.build_steps if s.on_cq]
      if not cq_steps:
        continue
      flake_reports[str(flake.name).strip()] = [
          s.reported_time for s in cq_steps
      ]
      count += 1
    print 'Adding %d' % count

  return_lst = {}
  count = 0
  for key in flake_reports.keys():
    for date in flake_reports[key]:
      if date >= start and date < end:
        count += 1
        if key in return_lst:
          return_lst[key] += 1
        else:
          return_lst[key] = 1
  return count, return_lst


def run_query():
  total_tests = 0

  query = WfSwarmingTask.query(WfSwarmingTask.requested_time >= start,
                               WfSwarmingTask.requested_time < end)
  swarming_tasks = query.fetch()

  distinct_tests = {}
  for swarming_task in swarming_tasks:
    for flaky_test in swarming_task.flaky_tests:
      total_tests += 1
      if flaky_test in distinct_tests:
        distinct_tests[str(flaky_test).strip()] += 1
      else:
        distinct_tests[str(flaky_test).strip()] = 1

  total_requests, distinct_requests = get_timestamped_requests()

  total_overlap = 0
  for key in distinct_tests.keys():
    # print key
    if key in distinct_requests:
      total_overlap += distinct_requests[key]

  print 'total swarming tasks ', total_tests
  print 'total requests ', total_requests
  print 'total overlap ', total_overlap

  # for key in distinct_requests.keys():
  #   print distinct_requests[key]


if __name__ == '__main__':
  run_query()