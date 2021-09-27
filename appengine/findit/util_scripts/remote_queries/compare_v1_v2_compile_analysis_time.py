# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Compares time-to-culprit for compile failures on v2 vs v1."""

import datetime
import pprint
import os
import sys
import math

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)

from local_libs import remote_api

from google.appengine.ext import ndb

from common.waterfall import failure_type
from findit_v2.model.compile_failure import (CompileFailure,
                                             CompileFailureAnalysis)
from model.wf_analysis import WfAnalysis


def formatTime(t):
  return t.strftime('%Y-%m-%d %H:%M:%S')


def fetchV2Analysis(analysisDict, start, end):
  cursor = None
  more = True
  count = 0

  while more:
    analyses, cursor, more = CompileFailureAnalysis.query(
        CompileFailureAnalysis.create_time >= start,
        CompileFailureAnalysis.create_time < end).fetch_page(
            1000, start_cursor=cursor)

    for analysis in analyses:
      if analysis.luci_project != 'chromium':
        continue
      count += 1
      build_id = str(analysis.build_id)
      compile_failure = analysis.compile_failure_keys[0].get()
      first_failed_build_id = compile_failure.first_failed_build_id
      # We only consider first failures, since they are full analysis
      if str(build_id) != str(first_failed_build_id):
        continue
      count += 1
      info = {}
      info['v2_create_time'] = formatTime(analysis.create_time),
      info['v2_end_time'] = formatTime(
          analysis.end_time) if analysis.end_time else 'N/A'
      info['v2_duration'] = (
          analysis.end_time -
          analysis.create_time).total_seconds() if analysis.end_time else 'N/A'
      info['builder_id'] = analysis.builder_id
      analysisDict[build_id] = info
  print 'Found {} v2 compile analyses'.format(count)


def fetchV1Analysis(analysisDict, start, end):
  # v1: Fetch all WFAnalysis entities for the period with type COMPILE.
  cursor = None
  more = True
  count = 0
  while more:
    analyses, cursor, more = WfAnalysis.query(
        WfAnalysis.build_start_time >= start,
        WfAnalysis.build_start_time < end).fetch_page(
            1000, start_cursor=cursor)
    for analysis in analyses:
      if failure_type.COMPILE != analysis.failure_type:
        continue
      count += 1
      build_id = analysis.build_id
      # We only care about analysis with v2 results
      if build_id not in analysisDict:
        continue
      # Aborted analysis got no meaningful data
      if analysis.aborted:
        continue
      info = analysisDict[build_id]
      info['build_id'] = build_id
      info['v1_request_time'] = formatTime(analysis.request_time)
      info['v1_end_time'] = formatTime(
          analysis.end_time) if analysis.end_time else 'N/A'
      info['v1_updated_time'] = formatTime(
          analysis.updated_time) if analysis.updated_time else 'N/A'
      # Use updated_time instead of end_time here because end_time seems to be
      # the end_time of heuristic analysis only, not the full analysis
      info['v1_duration'] = (
          analysis.updated_time - analysis.request_time
      ).total_seconds() if analysis.updated_time else 'N/A'
  print 'Found {} v1 compile analyses'.format(count)


def percentile(data, perc):
  size = len(data)
  return sorted(data)[int(math.ceil((size * perc) / 100)) - 1]


def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start = datetime.datetime(2021, 9, 18, 0, 0, 0)
  end = datetime.datetime(2021, 9, 24, 0, 0, 0)
  analysis = dict()
  fetchV2Analysis(analysis, start, end)
  fetchV1Analysis(analysis, start, end)

  FMT_STR = '{!s:<45} {!s:<20} {!s:<20} {!s:<20} {!s:<20} {!s:<20}'
  print FMT_STR.format('builder_id', 'build_id', 'v1_duration', 'v2_duration',
                       'v1_request_time', 'v2 _create_time')
  relevant_v1_durations = []
  relevant_v2_durations = []
  for build_id in analysis:
    info = analysis[build_id]
    print FMT_STR.format(info['builder_id'], build_id,
                         info.get('v1_duration', 'N/A'), info['v2_duration'],
                         info.get('v1_request_time', 'N/A'),
                         info['v2_create_time'])
    # Only compare runs > 60 secs
    if info.get('v1_duration', 0) > 60 and info.get('v2_duration', 0) > 60:
      if info.get('v1_duration') != 'N/A' and info.get('v2_duration') != 'N/A':

        relevant_v1_durations.append(info.get('v1_duration'))
        relevant_v2_durations.append(info.get('v2_duration'))

  print("\n For relevant analysis only\n")
  RELEVANT_FMT_STR = '{!s:<20} {!s:<20}'
  print RELEVANT_FMT_STR.format('v1_duration', 'v2_duration')
  for i in range(len(relevant_v1_durations)):
    print RELEVANT_FMT_STR.format(relevant_v1_durations[i],
                                  relevant_v2_durations[i])

  print("\n Results \n")
  if len(relevant_v1_durations) > 0:
    print 'V1 avg duration: {0}'.format(
        sum(relevant_v1_durations) / len(relevant_v1_durations))
    print 'V2 avg duration: {0}'.format(
        sum(relevant_v2_durations) / len(relevant_v2_durations))
    print 'V1 p50: {0}'.format(percentile(relevant_v1_durations, 50))
    print 'V2 p50: {0}'.format(percentile(relevant_v2_durations, 50))


if __name__ == '__main__':
  main()
