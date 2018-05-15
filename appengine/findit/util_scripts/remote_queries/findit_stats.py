# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Retrieves and prints data about flake analyses.

Gets commonly used stats for presentations & indications of overall product
health.
"""
import collections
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
remote_api.EnableFinditRemoteApi()

import time
import datetime

from google.appengine.ext import ndb

from common.waterfall import failure_type
from libs import analysis_status
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.wf_analysis import WfAnalysis

import numpy as np
import matplotlib.pyplot as plt

from waterfall.flake import triggering_sources

from model.wf_swarming_task import WfSwarmingTask
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis


def _GetAllWfSwarmingTasks(start_date, end_date, page_size):
  """
  Gets all the WfSwarmingTasks between the start and end dates with
  page size acting as the amount fetched from the data store at once.
  """
  cursor = None
  more = True

  while more:
    query = WfSwarmingTask.query(WfSwarmingTask.requested_time >= start_date,
                                 WfSwarmingTask.requested_time < end_date)
    tasks, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    print 'Processing %d, more=%s' % (len(tasks), more)
    for task in tasks:
      yield task


def PrintDetectedTestStats(start_date, end_date, page_size):
  """Print the number of detected tests (distinct/total)."""
  data = collections.defaultdict(lambda: collections.defaultdict(set))
  distinct_tests = set()

  for task in _GetAllWfSwarmingTasks(start_date, end_date, page_size):
    for failure_type, tests in task.classified_tests.iteritems():
      for test in tests:
        data[failure_type]['total_tests'].add('%s/%s/%s$%s$%s' % (task.master_name, task.builder_name, task.build_number, task.step_name, test))
        data[failure_type]['distinct_tests'].add(test)

  for failure_type, tests in data.iteritems():
    print '---------------%s---------------' % failure_type
    for category, l in tests.iteritems():
      print '%s detected: %d' % (category, len(l))


def CountCompileFailures(start_date, end_date, page_size):
  cursor = None
  more = True
  # master -> builder -> build
  data = collections.defaultdict(lambda: collections.defaultdict(set))
  while more:
    query = WfAnalysis.query(WfAnalysis.build_start_time >= start_date,
                             WfAnalysis.build_start_time < end_date)
    analyses, cursor, more = query.fetch_page(page_size, start_cursor=cursor)
    print 'Processing %d analyses, more=%s' % (len(analyses), more)
    for analysis in analyses:
      if analysis.failure_type != failure_type.COMPILE:
        continue
      data[analysis.master_name][analysis.builder_name].add(analysis.build_number)

  total = 0
  for master, builders in data.iteritems():
    for builder, builds in builders.iteritems():
      builds = sorted(list(builds))
      count = 0
      for bn in builds:
        if bn + 1 not in builds:
          count += 1
      total += count
      print '%s/%s: %d' % (master, builder, count)
  print 'All total: %d' % total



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
  regression_range_errors = 0
  total_culprit_analyses = 0
  culprit_errors = 0

  for analysis in flake_analyses:
    distinct_analyses.add(analysis.test_name)

    # Errors for regression range.
    if analysis.status == analysis_status.ERROR:
      regression_range_errors += 1

    if analysis.try_job_status != analysis_status.SKIPPED:
      total_culprit_analyses += 1
    if analysis.try_job_status == analysis_status.ERROR:
      culprit_errors += 1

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

  output = (
      'Flake Analyzer metrics for {start_date} --> {end_date}.\n'
      'Total analyses done: {total_analyses} ({distinct_tests} '
      'distinct tests).\n'
      'Total regression ranges identified: {total_regression_ranges} of '
      '{total_analyses} analyses ({regression_range_identification_rate:.0f}%).\n'
      'Regression range errors: {regression_range_errors} of '
      '{total_analyses} ({regression_range_error_rate:.0f}%).\n'
      'Total culprit analyses done: {total_culprit_analyses} on '
      '{total_regression_ranges} regression ranges '
      '({culprit_analysis_rate:.0f}%).\n'
      'Total culprits identified: {culprits_identified} of '
      '{total_culprit_analyses} total culprit analyses '
      '({identified_culprit_rate:.0f}).\n'
      'Culprit analysis errors: {culprit_analysis_errors} on '
      '{total_culprit_analyses} culprit analyses '
      '({culprit_analysis_error_rate:.0f}%).\n')

  print output.format(
      start_date=start_date,
      end_date=end_date,
      total_analyses=total_analyses,
      distinct_tests=len(distinct_analyses),
      total_regression_ranges=regression_ranges_identified,
      regression_range_identification_rate=100 *
      regression_range_detection_rate,
      regression_range_errors=regression_range_errors,
      regression_range_error_rate=100 * float(regression_range_errors) /
      total_analyses,
      total_culprit_analyses=total_culprit_analyses,
      culprit_analysis_rate=100 * float(total_culprit_analyses) /
      total_analyses,
      culprits_identified=number_of_culprits_identified,
      identified_culprit_rate=100 * culprit_notification_rate,
      culprit_analysis_errors=culprit_errors,
      culprit_analysis_error_rate=100 * float(culprit_errors) /
      total_culprit_analyses)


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
  end_date = datetime.datetime(2018, 5, 15)
  start_date = datetime.datetime(2018, 1, 1)
  page_size = 500
  delta_days = 15

  #PlotAnalysisDurationOverTime(start_date, end_date, delta_days, page_size)
  #PlotAnalysesOverTime(start_date, end_date, delta_days, page_size)
  #PrintFlakeAnalysesStats(end_date - datetime.timedelta(days=7), end_date, page_size)
  #PrintDetectedTestStats(start_date, end_date, page_size)
  CountCompileFailures(start_date, end_date, page_size)


if __name__ == '__main__':
  run()
