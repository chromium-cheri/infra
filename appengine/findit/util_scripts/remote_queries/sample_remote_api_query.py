# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""An example of using Remote API to query datastore on live App Engine."""

import os
import sys

# Append path of Findit root directory to import remote_api.
_FINDIT_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)
sys.path.insert(0, _FINDIT_DIR)

# During importing, sys.path will be setup appropriately.
from local_libs import remote_api  # pylint: disable=W
# Set up the Remote API to use services on the live App Engine.
remote_api.EnableFinditRemoteApi()

#from handlers.code_coverage import ProcessCodeCoverageData
#x = ProcessCodeCoverageData()
#x.processCodeCoverageData(8924288958787033248)


from google.appengine.ext import ndb
#from model.code_coverage import CoverageData
"""
data = ndb.Key(CoverageData, '0005b531900accfa7581c3739ec80e0c7c2dd2ea').get()

print data.data
"""

most_recent_visible_reports = PostsubmitReport.query(
      PostsubmitReport.server_host == report.server_host,
      PostsubmitReport.project == report.project, PostsubmitReport.visible ==
      True).order(-PostsubmitReport.commit_position).order(
          -PostsubmitReport.commit_timestamp).fetch(1)

def _GetLineCoveragePercentage(report):
  line_coverage_percentage = None
  summary = report.summary_metrics
  for feature_summary in summary:
    if feature_summary['name'] != 'line':
      continue

    line_coverage_percentage = float(
        feature_summary['covered']) / feature_summary['total']

  assert line_coverage_percentage is not None, (
      'Given report has invalid summary')
  return line_coverage_percentage

print _GetLineCoveragePercentage(most_recent_visible_reports[0])