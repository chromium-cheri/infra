# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Compares time-to-culprit for compile failures on v2 vs v1."""

import datetime
import os
import sys

_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)

from local_libs import remote_api

from google.appengine.ext import ndb

from common.waterfall import failure_type
from findit_v2.model.compile_failure import CompileFailureAnalysis
from model.wf_analysis import WfAnalysis


def printV1Analyses(start, end):
  # v1: Fetch all WFAnalysis entities for the period with type COMPILE.
  cursor = None
  more = True
  count = 0
  FMT_STR = '{!s:<45} {!s:<20} {!s:<20} {!s:<20}'
  print FMT_STR.format('builder_name', 'build_number', 'request_time',
                       'duration')
  while more:
    analyses, cursor, more = WfAnalysis.query(
        WfAnalysis.build_start_time >= start,
        WfAnalysis.build_start_time < end).fetch_page(
            100, start_cursor=cursor)
    for analysis in analyses:
      if analysis.result_status != failure_type.COMPILE:
        continue
      count += 1
      if analysis.end_time is None:
        duration = 'N/A'
      else:
        duration = analysis.end_time - analysis.request_time
      print FMT_STR.format(analysis.builder_name, analysis.build_number,
                           analysis.request_time.strftime('%Y-%m-%d %H:%M:%S'),
                           duration)
  print 'Found {} v1 compile analyses'.format(count)


def printV2Analyses(start, end):
  # v2: Fetch all CompileFailureAnalysis entities for the period.
  cursor = None
  more = True
  count = 0
  FMT_STR = '{!s:<45} {!s:<20} {!s:<20} {!s:<20}'
  print FMT_STR.format('builder_name', 'build_number', 'request_time',
                       'duration')
  while more:
    analyses, cursor, more = CompileFailureAnalysis.query(
        CompileFailureAnalysis.create_time >= start,
        CompileFailureAnalysis.create_time < end).fetch_page(
            100, start_cursor=cursor)
    for analysis in analyses:
      print analysis.luci_project
      if analysis.luci_project != 'chromium':
        continue
      count += 1
      if analysis.end_time is None:
        duration = 'N/A'
      else:
        duration = analysis.end_time - analysis.create_time
      print FMT_STR.format(analysis.builder_id, analysis.build_id,
                           analysis.request_time.strftime('%Y-%m-%d %H:%M:%S'),
                           duration)
  print 'Found {} v2 compile analyses'.format(count)


def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start = datetime.datetime(2020, 11, 8, 0, 0, 0)
  end = datetime.datetime(2020, 11, 9, 0, 0, 0)

  printV2Analyses(start, end)
  printV1Analyses(start, end)


if __name__ == '__main__':
  main()
