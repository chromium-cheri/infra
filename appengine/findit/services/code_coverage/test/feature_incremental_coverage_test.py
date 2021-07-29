# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
from datetime import datetime
from datetime import timedelta
from libs import time_util

from google.appengine.ext import ndb
from libs import time_util
from waterfall.test.wf_testcase import WaterfallTestCase
from model.code_coverage import FileCoverageData
from model.code_coverage import PostsubmitReport
from services.code_coverage import code_coverage_util
from services.code_coverage import feature_incremental_coverage
from services import bigquery_helper

_DEFAULT_LUCI_PROJECT = 'chromium'


def _CreateMockMergedChange(commit, parent_commit, filepath):
  return {
      'current_revision': commit,
      'revisions': {
          commit: {
              'commit': {
                  'parents': [{
                      'commit': parent_commit
                  }]
              },
              'files': {
                  filepath: {}
              }
          }
      }
  }


class FeatureIncrementalCoverageTest(WaterfallTestCase):

  @mock.patch.object(time_util, 'GetUTCNow', return_value=datetime(2020, 9, 21))
  @mock.patch.object(
      feature_incremental_coverage,
      '_GetWatchedFeatureHashtags',
      return_value=['my_feature'])
  @mock.patch.object(bigquery_helper, '_GetBigqueryClient')
  @mock.patch.object(bigquery_helper, 'ReportRowsToBigquery', return_value={})
  @mock.patch.object(feature_incremental_coverage, '_GetFileContentAtCommit')
  @mock.patch.object(code_coverage_util, 'FetchMergedChangesWithHashtag')
  def testExportAbsoluteCoverageForBuilder_shouldSelectLatestReport(
      self, mock_merged_changes, mock_file_content, mocked_report_rows, *_):

    postsubmit_report = PostsubmitReport.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='rev',
        bucket='ci',
        builder='linux-code-coverage',
        commit_timestamp=datetime(2020, 1, 7),
        manifest=[],
        summary_metrics={},
        build_id=2000,
        visible=True)
    postsubmit_report.put()
    file_coverage_data = FileCoverageData.Create(
        server_host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/master',
        revision='rev',
        path='//myfile.cc',
        bucket='ci',
        builder='linux-code-coverage',
        data={'lines': [{
            'count': 100,
            'first': 1,
            'last': 2
        }]})
    file_coverage_data.put()

    mock_merged_changes.return_value = [
        _CreateMockMergedChange('c1', 'p1', 'myfile.cc')
    ]

    latest_content = ['line1', 'line2']
    content_at_feature_commit = ['line1', 'line2']
    content_at_parent_commit = []

    mock_file_content.side_effect = [
        latest_content, content_at_feature_commit, content_at_parent_commit
    ]

    feature_incremental_coverage._ExportFeatureCoverage(postsubmit_report)

    expected_bq_rows = [{
        'project': 'chromium/src',
        'revision': 'new_rev',
        'builder': 'linux-code-coverage',
        'gerrit_hashtag': 'my_feature',
        'path': 'myfile.cc',
        'total_lines': 2,
        'covered_lines': 2,
        'commit_timestamp': '2020-01-07T00:00:00',
        'insert_timestamp': '2020-09-21T00:00:00',
    }]
    mocked_report_rows.assert_called_with(expected_bq_rows, 'findit-for-me',
                                          'code_coverage_summaries',
                                          'feature_coverage')
