# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Retrieves and prints data about flake analyses.

Gets commonly used stats for presentations & indications of overall product
health.
"""

import datetime
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from local_libs import remote_api

from google.appengine.ext import ndb

from model.wf_swarming_task import WfSwarmingTask
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis


def _GetAllWfSwarmingTasks(start_date, end_date, page_size):
  """
  Gets all the WfSwarmingTasks between the start and end dates with
  page size acting as the amount fetched from the data store at once.
  """
  all_tasks = []
  cursor = None
  more = True

  while more:
    query = WfSwarmingTask.query(WfSwarmingTask.requested_time >= start_date,
                                 WfSwarmingTask.requested_time < end_date)
    tasks, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    all_tasks.extend(tasks)

  return all_tasks


def _PrintDetectedTestStats(tasks):
  """Print the number of detected tests (distinct/total)."""
  total_tests = 0
  distinct_tests = set()

  for task in tasks:
    total_tests += len(task.flaky_tests)
    for test in task.flaky_tests:
      distinct_tests.add(test)

  print 'Total flaky tests detected: %d' % total_tests
  print 'Distinct flaky tests detected: %d' % len(distinct_tests)


def _GetAllAnalyses(start_date, end_date, page_size):
  """
  Gets all the MasterFlakeAnalyses between the start and end dates with
  page size acting as the amount fetched from the data store at once.
  """
  all_analyses = []
  cursor = None
  more = True

  while more:
    query = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time >= start_date,
        MasterFlakeAnalysis.request_time < end_date)
    analyses, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    all_analyses.extend(analyses)

  return all_analyses


def _PrintFlakeAnalysesStats(flake_analyses):
  """
  Print the number of analyses completed, regression ranges idenified
  and information about culprits identified and notified.
  """
  total_analyses = 0
  distinct_analyses = set()

  regression_ranges_identified = 0
  culprits_identified = set()
  culprits_notified = set()

  for analysis in flake_analyses:
    total_analyses += 1
    distinct_analyses.add(analysis.test_name)

    if analysis.suspected_flake_build_number is not None:
      regression_ranges_identified += 1
    if analysis.culprit_urlsafe_key:
      culprits_identified.add(analysis.culprit_urlsafe_key)
      culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
      if culprit.cr_notified:
        culprits_notified.add(analysis.culprit_urlsafe_key)

  regression_range_detection_rate = (
      float(regression_ranges_identified) / total_analyses
      if total_analyses else 0)
  number_of_culprits_identified = len(culprits_identified)
  number_of_culprits_notified = len(culprits_notified)
  culprit_detection_rate = (
      float(number_of_culprits_identified) / regression_ranges_identified
      if regression_ranges_identified else 0)
  culprit_notification_rate = (
      float(number_of_culprits_notified) / number_of_culprits_identified
      if culprits_identified else 0)

  print 'Total analyses: %d, (%d distinct tests)' % (total_analyses,
                                                     len(distinct_analyses))
  print 'Regression ranges identified %d (%d%%)' % (
      regression_ranges_identified, 100 * regression_range_detection_rate)
  print 'Culprits identfied %d (%d%%)' % (number_of_culprits_identified,
                                          100 * culprit_detection_rate)
  print 'Culprits notified %d (%d%%)' % (number_of_culprits_notified,
                                         100 * culprit_notification_rate)


def run():
  """Main entry point."""
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start_date = datetime.datetime(2017, 10, 1)
  end_date = datetime.datetime(2017, 12, 31)
  page_size = 500

  flake_analyses = _GetAllAnalyses(start_date, end_date, page_size)
  _PrintFlakeAnalysesStats(flake_analyses)

  tests = _GetAllWfSwarmingTasks(start_date, end_date, page_size)
  _PrintDetectedTestStats(tests)


if __name__ == '__main__':
  run()
