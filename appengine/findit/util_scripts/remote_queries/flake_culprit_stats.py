# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Pulls historical try job metadata from Findit and prints a report."""

import datetime
import os
import sys


_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(1, _FINDIT_DIR)
from local_libs import remote_api

from google.appengine.ext import ndb
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis


def _GetAllAnalyses(start_date, end_date, page_size):
  all_analyses = []
  cursor = None
  more = True

  while more:
    query = MasterFlakeAnalysis.query(
        MasterFlakeAnalysis.request_time >= start_date,
        MasterFlakeAnalysis.request_time < end_date)
    analyses, cursor, more = query.fetch_page(
        page_size, start_cursor=cursor)
    all_analyses.extend(analyses)

  return all_analyses

def _PrintFlakeAnalysesStats(flake_analyses):
  total_analyses = 0
  regression_ranges_identified = 0
  culprits_identified = set()
  culprits_notified = set()

  for analysis in flake_analyses:
    total_analyses += 1
    if analysis.suspected_flake_build_number is not None:
      regression_ranges_identified += 1
    if analysis.culprit_urlsafe_key:
      culprits_identified.add(analysis.culprit_urlsafe_key)
      culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
      if culprit.cr_notified:
        culprits_notified.add(analysis.culprit_urlsafe_key)

  regression_range_detection_rate = (
      float(regression_ranges_identified) / total_analyses if
      total_analyses else 0)
  number_of_culprits_identified = len(culprits_identified)
  number_of_culprits_notified = len(culprits_notified)
  culprit_detection_rate = (
      float(number_of_culprits_identified) / regression_ranges_identified if
      regression_ranges_identified else 0)
  culprit_notification_rate = (
      float(number_of_culprits_notified) / number_of_culprits_identified if
      culprits_identified else 0)

  print 'Total analyses: %d' % total_analyses
  print 'Regression ranges identified %d (%d%%)' % (
      regression_ranges_identified, 100 * regression_range_detection_rate)
  print 'Culprits identfied %d (%d%%)' % (
      number_of_culprits_identified, 100 * culprit_detection_rate)
  print 'Culprits notified %d (%d%%)' % (
      number_of_culprits_notified, 100 * culprit_notification_rate)


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start_date = datetime.datetime(2017, 4, 20)
  end_date = datetime.datetime(2017, 10, 20)
  page_size = 1000

  flake_analyses = _GetAllAnalyses(start_date, end_date, page_size)
  _PrintFlakeAnalysesStats(flake_analyses)
