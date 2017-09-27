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
import numpy

# start = datetime.datetime(2017, 2, 1)
# end = datetime.datetime(2017, 8, 1)

start = datetime.datetime(2017, 7, 1)
end = datetime.datetime(2017, 8, 1)


class FlakyTestData:

  def __init__(self, flaky_tests, flaky_test_instance_map, flaky_test_date_map):
    self.flaky_tests = flaky_tests
    self.flaky_test_instance_map = flaky_test_instance_map
    self.flaky_test_date_map = flaky_test_date_map

    self.total_occurances = 0
    for test in flaky_test_instance_map:
      self.total_occurances += flaky_test_instance_map[test]

  def GetDate(self, flaky_test):
    if flaky_test not in self.flaky_tests:
      return None
    return self.flaky_test_date_map[flaky_test]

  def GetTotal(self):
    return self.total_occurances

  def GetDistinct(self):
    return len(self.flaky_tests)

  def GetTotalOverlap(self, other):
    total = 0
    for test in other.flaky_test_instance_map:
      if test in self.flaky_test_instance_map:
        total += self.flaky_test_instance_map[test]
    return total

  def GetDistinctOverlap(self, other):
    total = 0
    for test in other.flaky_test_instance_map:
      if test in self.flaky_test_instance_map:
        total += 1
    return total


def get_ctf_requests():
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
    for flake in flakes:
      if flake.is_step:
        continue
      cq_steps = [s for s in flake.build_steps if s.on_cq]
      if not cq_steps:
        continue
      flake_reports[str(flake.name).strip()] = [
          s.reported_time for s in cq_steps
      ]

  instance_map = {}
  date_map = {}
  for key in flake_reports.keys():
    for date in flake_reports[key]:
      if date >= start and date < end:
        # Map the earliest date of this flake.
        if key in date_map:
          if date < date_map[key]:
            date_map[key] = date
        else:
          date_map[key] = date

        # Count each instance of this flake.
        if key in instance_map:
          instance_map[key] += 1
        else:
          instance_map[key] = 1

  return FlakyTestData(instance_map.keys(), instance_map, date_map)


def get_wf_flaky_tests():
  query = WfSwarmingTask.query(WfSwarmingTask.created_time >= start,
                               WfSwarmingTask.created_time < end)

  instance_map = {}
  date_map = {}
  more = True
  cursor = None
  while more:
    results, cursor, more = query.fetch_page(500, start_cursor=cursor)
    print 'Processing %d records' % len(results)
    for swarming_task in results:
      for flaky_test in swarming_task.flaky_tests:
        flake = str(flaky_test).strip()

        # Map the earliest date of this flake.
        if flake in date_map:
          if swarming_task.created_time < date_map[flake]:
            date_map[flake] = swarming_task.created_time
        else:
          date_map[flake] = swarming_task.created_time

        # Count each instance of this flake.
        if flaky_test in instance_map:
          instance_map[flake] += 1
        else:
          instance_map[flake] = 1

  return FlakyTestData(instance_map.keys(), instance_map, date_map)


def run_query():
  cq_data = get_ctf_requests()
  wf_data = get_wf_flaky_tests()

  dt_lst = []
  for test in wf_data.flaky_tests:
    if test in cq_data.flaky_tests:
      wf_time = wf_data.GetDate(test)
      cq_time = cq_data.GetDate(test)
      dt = wf_time - cq_time
      dt_lst.append(dt.total_seconds())

  arr = numpy.array(dt_lst)
  std_dev = numpy.std(arr)
  median = numpy.median(arr)

  print std_dev
  print median

  dt_avg = sum(dt_lst) / len(dt_lst)
  print('Average time delta between findit + ctf'
        ' (negative means findit was first): ', dt_avg)
  print 'total occurrences of flaky tests on waterfall ', wf_data.GetTotal()
  print 'total occurrence of flaky tests on CQ ', cq_data.GetTotal()
  print('total overlap of occurrences of the same test',
        cq_data.GetTotalOverlap(wf_data))

  print 'total distinct flaky tests on waterfall ', wf_data.GetDistinct()
  print 'total distinct flaky tests on CQ', cq_data.GetDistinct()
  print 'total overlap of distinct flaky tests', cq_data.GetDistinctOverlap(
      wf_data)


if __name__ == '__main__':
  # get_ctf_requests()
  run_query()