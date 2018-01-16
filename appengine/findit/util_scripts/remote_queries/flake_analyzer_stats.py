# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Retrieves and prints data about flake analyses.

Gets commonly used stats for presentations & indications of overall product
health.
"""
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
_THIRD_PARTY_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, 'third_party')
sys.path.insert(1, _FINDIT_DIR)
sys.path.insert(0, _THIRD_PARTY_DIR)

from local_libs import remote_api
# Activate us as findit prod.
remote_api.EnableRemoteApi(app_id='findit-for-me')

import time
import datetime

from google.appengine.ext import ndb

from model.flake.master_flake_analysis import MasterFlakeAnalysis

import numpy as np
import matplotlib.pyplot as plt
import matplotlib.dates as mdates

from waterfall.flake import triggering_sources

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


def PrintDetectedTestStats(start_date, end_date, page_size):
  """Print the number of detected tests (distinct/total)."""
  tasks = _GetAllWfSwarmingTasks(start_date, end_date, page_size)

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


def PrintFlakeAnalysesStats(start_date, end_date, page_size):
  """
  Print the number of analyses completed, regression ranges idenified
  and information about culprits identified and notified.
  """
  flake_analyses = _GetAllAnalyses(start_date, end_date, page_size)

  total_analyses = len(flake_analyses)
  distinct_analyses = set()

  regression_ranges_identified = 0
  culprits_identified = set()
  culprits_notified = set()

  for analysis in flake_analyses:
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


def _PlotAndShow(pairs, ylabel):
  desc = []
  for x, y, z in pairs:
    desc.append(z)
    plt.plot(x, y)

  plt.legend(desc, loc='upper left')
  plt.ylabel(ylabel)
  plt.show()


def PlotAnalysesOverTime(start_date, end_date, delta_days, page_size):
  dates = []
  wf_analyses = []
  api_analyses = []
  manual_analyses = []

  current_timestamp = int(
      time.mktime(start_date.timetuple()) + delta_days * 24 * 60 * 60)
  previous_dt = start_date
  current_dt = datetime.datetime.fromtimestamp(current_timestamp)
  while current_dt <= end_date:
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)
    dates.append(current_dt)

    n_api_analyses = 0
    n_wf_analyses = 0
    n_manual_analyses = 0
    analyses = _GetAllAnalyses(previous_dt, current_dt, page_size)
    for analysis in analyses:
      if analysis.triggering_source == triggering_sources.FINDIT_API:
        n_api_analyses += 1
      if analysis.triggering_source == triggering_sources.FINDIT_PIPELINE:
        n_wf_analyses += 1
      if analysis.triggering_source == triggering_sources.FINDIT_UI:
        n_manual_analyses += 1

    api_analyses.append(n_api_analyses)
    wf_analyses.append(n_wf_analyses)
    manual_analyses.append(n_manual_analyses)

    current_timestamp = current_timestamp + delta_days * 24 * 60 * 60
    previous_dt = current_dt
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)

  _PlotAndShow([(dates, wf_analyses, 'Analyses from Waterfall'),
                (dates, api_analyses, 'Analyses from Commit Queue'),
                (dates, manual_analyses, 'Manually triggered')],
               'Number of analyses')


def PlotAnalysisDurationOverTime(start_date, end_date, delta_days, page_size):
  nothing_found_dates = []
  regression_found_dates = []
  culprit_found_dates = []

  nothing_found_y = []
  regression_found_y = []
  culprit_found_y = []

  current_timestamp = int(
      time.mktime(start_date.timetuple()) + delta_days * 24 * 60 * 60)
  previous_dt = start_date
  current_dt = datetime.datetime.fromtimestamp(current_timestamp)

  while current_dt < end_date:
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)
    analyses = _GetAllAnalyses(previous_dt, current_dt, page_size)

    nothing_found = []
    regression_range_found = []
    culprit_found = []
    for analysis in analyses:
      if (not analysis.data_points or not analysis.start_time or
          not analysis.end_time):
        continue

      if len(analysis.data_points) <= 1:
        if current_dt not in nothing_found_dates:
          nothing_found_dates.append(current_dt)
        nothing_found.append(analysis)
      elif (analysis.suspected_flake_build_number is not None and
            analysis.culprit_urlsafe_key is None):
        if current_dt not in regression_found_dates:
          regression_found_dates.append(current_dt)
        regression_range_found.append(analysis)
      elif analysis.culprit_urlsafe_key:
        if current_dt not in culprit_found_dates:
          culprit_found_dates.append(current_dt)
        culprit_found.append(analysis)

    avg = np.array([(analysis.end_time - analysis.request_time).total_seconds()
                    for analysis in nothing_found
                    if analysis.end_time])
    if avg.any():
      nothing_found_y.append(np.median(avg) / 60.0 / 60.0)

    avg = np.array([(analysis.end_time - analysis.request_time).total_seconds()
                    for analysis in regression_range_found
                    if analysis.end_time])
    if avg.any():
      regression_found_y.append(np.median(avg) / 60.0 / 60.0)

    avg = np.array([(analysis.end_time - analysis.request_time).total_seconds()
                    for analysis in culprit_found
                    if analysis.end_time])
    if avg.any():
      culprit_found_y.append(np.median(avg) / 60.0 / 60.0)

    current_timestamp = current_timestamp + delta_days * 24 * 60 * 60
    previous_dt = current_dt
    current_dt = datetime.datetime.fromtimestamp(current_timestamp)

  _PlotAndShow(
      [(nothing_found_dates, nothing_found_y, 'nothing found'),
       (regression_found_dates, regression_found_y, 'regression range found'),
       (culprit_found_dates, culprit_found_y, 'culprit found')],
      'Duration (hours)')


def run():
  """Main entry point."""
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start_date = datetime.datetime(2017, 8, 15)
  end_date = datetime.datetime(2018, 1, 15)
  page_size = 500
  delta_days = 15

  PlotAnalysisDurationOverTime(start_date, end_date, delta_days, page_size)
  # PlotAnalysesOverTime(start_date, end_date, delta_days, page_size)
  # PrintFlakeAnalysesStats(start_date, end_date, page_size)
  # PrintDetectedTestStats(start_date, end_date, page_size)


if __name__ == '__main__':
  run()
