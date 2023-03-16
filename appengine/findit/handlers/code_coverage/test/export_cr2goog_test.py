# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock
import webapp2

from handlers.code_coverage import export_cr2goog
from handlers.code_coverage import utils
from gae_libs.handlers.base_handler import BaseHandler
from services import bigquery_helper
from waterfall.test.wf_testcase import WaterfallTestCase


class ExportCr2googTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/coverage/cron/export-cr2goog', export_cr2goog.ExportCr2GoogCron),
  ],
                                       debug=True)

  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  @mock.patch.object(
      utils,
      'GetFileContentFromGs',
      return_value=json.dumps({'def@chromium.org': 'def@google.com'}))
  @mock.patch.object(export_cr2goog, '_GetRunId', return_value=123)
  @mock.patch.object(bigquery_helper, 'ReportRowsToBigquery', return_value={})
  def testRowsAddedtoBigquery(self, mocked_report_rows, *_):
    response = self.test_app.get('/coverage/cron/export-cr2goog')
    expected_bqrows = [{
        'chromium': 'def@chromium.org',
        'google': 'def@google.com',
        'run_id': 123
    }]
    mocked_report_rows.assert_called_with(expected_bqrows, 'findit-for-me',
                                          'code_coverage_summaries', 'cr2goog')
    self.assertEqual(200, response.status_int)
