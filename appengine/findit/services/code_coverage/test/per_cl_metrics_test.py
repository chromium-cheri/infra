# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
from datetime import datetime
from datetime import timedelta
from libs import time_util

from parameterized import parameterized

from google.appengine.ext import ndb
from libs import time_util
from waterfall.test.wf_testcase import WaterfallTestCase
from model.code_coverage import PresubmitCoverageData
from model.code_coverage import CLPatchset
from services.code_coverage import per_cl_metrics
from services import bigquery_helper
from services import test_tag_util

_DEFAULT_LUCI_PROJECT = 'chromium'


class PerClMetricsTest(WaterfallTestCase):

  @parameterized.expand([(
      # multipleFiles_shouldAddCoverages
      {
          'datastore_entity':
              PresubmitCoverageData(
                  key=ndb.Key('PresubmitCoverageData', 'chromium$123$1'),
                  cl_patchset=CLPatchset(
                      change=123,
                      patchset=1,
                      server_host="http://coverageserver.com"),
                  incremental_percentages=[
                      {
                          "path": "//chrome/browser/abc",
                          "covered_lines": 100,
                          "total_lines": 100
                      },
                      {
                          "path": "//chrome/browser/xyz",
                          "covered_lines": 50,
                          "total_lines": 100
                      },
                  ],
                  absolute_percentages=[
                      {
                          "path": "//chrome/browser/abc",
                          "covered_lines": 1000,
                          "total_lines": 1000
                      },
                      {
                          "path": "//chrome/browser/xyz",
                          "covered_lines": 500,
                          "total_lines": 1000
                      },
                  ],
                  data={}),
          'expected_bqrows': [{
              'cl_number': 123,
              'cl_patchset': 1,
              'server_host': "http://coverageserver.com",
              'coverage': [{
                  'total_lines_incremental': 100,
                  'covered_lines_incremental': 100,
                  'total_lines_absolute': 1000,
                  'covered_lines_absolute': 1000,
                  'path': 'chrome/browser/abc',
                  'directory': 'chrome/browser/',
                  'component': 'my_component',
                  'team': 'my_team'
              }, {
                  'total_lines_incremental': 100,
                  'covered_lines_incremental': 50,
                  'total_lines_absolute': 1000,
                  'covered_lines_absolute': 500,
                  'path': 'chrome/browser/xyz',
                  'directory': 'chrome/browser/',
                  'component': 'my_component',
                  'team': 'my_team'
              }],
              'insert_timestamp': '2020-09-21T00:00:00',
          }]
      },)])
  @mock.patch.object(
      test_tag_util,
      'GetChromiumDirectoryToComponentMapping',
      return_value={"chrome/browser/": "my_component"})
  @mock.patch.object(
      test_tag_util,
      'GetChromiumDirectoryToTeamMapping',
      return_value={"chrome/browser/": "my_team"})
  @mock.patch.object(time_util, 'GetUTCNow', return_value=datetime(2020, 9, 21))
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  @mock.patch.object(bigquery_helper, 'ReportRowsToBigquery', return_value={})
  def testExportPerClCoverageMetrics(self, cases, mocked_report_rows, *_):
    cases['datastore_entity'].put()
    per_cl_metrics.ExportPerClCoverageMetrics()
    # We cannot set a fixed value of update_timestamp in tests because
    # query filters out entities older than a week. This may
    # cause a weird behavior in tests, where 'insert_timestamp'
    # in bq data is less than 'coverage_timestamp' in tests,
    # but this is all we have and it won't happen in production
    expected_bqrow = cases['expected_bqrows'][0]
    expected_bqrow['coverage_timestamp'] = cases[
        'datastore_entity'].update_timestamp.isoformat()
    mocked_report_rows.assert_called_with([expected_bqrow], 'findit-for-me',
                                          'code_coverage_summaries',
                                          'per_cl_coverage')
