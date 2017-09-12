import os
import sys
import datetime

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from local_libs import remote_api
from libs import analysis_status

from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.wf_swarming_task import WfSwarmingTask


def run_query():
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  START_DATE = datetime.datetime(2017, 7, 1)
  END_DATE = datetime.datetime(2017, 9, 1)
  print "Date range {} - {}".format(START_DATE, END_DATE)

  query = WfSwarmingTask.query(WfSwarmingTask.requested_time >= START_DATE,
                               WfSwarmingTask.requested_time < END_DATE)
  all_swarming_tasks = query.fetch()
  print "Waterfall swarming tasks run: {0}".format(len(all_swarming_tasks))

  all_flaky_tests = set()
  for swarming_task in all_swarming_tasks:
    for flaky_test in swarming_task.flaky_tests:
      entry = "{0}/{1}/{2}/{3}".format(swarming_task.master_name,
                                       swarming_task.builder_name,
                                       swarming_task.step_name, flaky_test)
      all_flaky_tests.add(entry)
  print all_flaky_tests
  print "All flaky tests detected on waterfall: {0}".format(
      len(all_flaky_tests))

  query = MasterFlakeAnalysis.query(
      MasterFlakeAnalysis.request_time >= START_DATE,
      MasterFlakeAnalysis.request_time < END_DATE)
  run_flake_analyses = query.fetch()

  run_flaky_tests = set()
  for flake_analysis in run_flake_analyses:
    entry = "{0}/{1}/{2}/{3}".format(
        flake_analysis.master_name, flake_analysis.builder_name,
        flake_analysis.step_name, flake_analysis.test_name)
    run_flaky_tests.add(entry)
  print "Flaky tests analyzed: {0}".format(len(run_flaky_tests))

  flaky_tests_not_run = all_flaky_tests - run_flaky_tests
  print "Flaky tests that were detected but not run {0}".format(
      len(flaky_tests_not_run))


if __name__ == '__main__':
  run_query()