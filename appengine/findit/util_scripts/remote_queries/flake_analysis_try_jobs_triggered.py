# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Determines flake analyses that should have triggered culprit analyses."""

import datetime
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from local_libs import remote_api

from model.flake.master_flake_analysis import MasterFlakeAnalysis
from waterfall.flake import flake_constants
from waterfall.flake import lookback_algorithm


def _DataPointBeforeSuspectIsFullyStable(analysis):
  previous_data_point = analysis.FindMatchingDataPointWithBuildNumber(
      analysis.suspected_flake_build_number - 1)
  assert previous_data_point

  return lookback_algorithm.IsFullyStable(previous_data_point.pass_rate)


def _HasHeuristicResults(analysis):
  """Determines whether an analysis has heuristic results."""
  return bool(analysis.suspect_urlsafe_keys)


def _ShouldRunTryJobs(analysis):
  """Determines whether try jobs should be run.

  Rules should be followed in order of precedence:
  1. Never run try jobs against blacklisted masters.
  2. Never run try jobs if there is no suspected flake build.
  3. Never run try jobs if the stable build before the suspect isn't a full 100%
     passing or failing.
  4. Always run try jobs if heuristic analysis suggests a culprit.

  Args:
    analysis (MasterFlakeAnalysis): The main analysis being run.
  Returns:
    Boolean whether try jobs should be run after identifying a suspected build
        cycle.
  """
  if analysis.master_name in flake_constants.UNSUPPORTED_MASTERS_FOR_TRY_JOBS:
    return False

  if analysis.suspected_flake_build_number is None:
    return False

  if not _DataPointBeforeSuspectIsFullyStable(analysis):
    return False

  if _HasHeuristicResults(analysis):
    return True

  return True


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  START_DATE = datetime.datetime(2017, 10, 1)
  END_DATE = datetime.datetime(2017, 12, 31)

  flake_analysis_query = MasterFlakeAnalysis.query(
      MasterFlakeAnalysis.request_time >= START_DATE,
      MasterFlakeAnalysis.request_time <= END_DATE)

  cursor = None
  more = True
  all_analyses = []

  while more:
    analyses, cursor, more = flake_analysis_query.fetch_page(
        1000, start_cursor=cursor)
    all_analyses.extend(analyses)

  analyses_needing_try_jobs = 0
  analyses_with_try_jobs = 0

  for analysis in all_analyses:
    if _ShouldRunTryJobs(analysis):
      analyses_needing_try_jobs += 1
    if analysis.culprit_urlsafe_key:
      analyses_with_try_jobs += 1

  print 'Analyses with try jobs %d' % analyses_with_try_jobs
  print('Analyses that were supposed to run try jobs %d' %
        analyses_needing_try_jobs)
  print 'Total number of analyess: %d' % len(all_analyses)
