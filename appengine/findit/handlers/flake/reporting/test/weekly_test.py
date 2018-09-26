# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import mock

import webapp2

from libs import time_util
from handlers.flake.reporting import weekly
from services.flake_reporting import component
from waterfall.test import wf_testcase


class PrepareWeeklyFlakinessReportTest(wf_testcase.WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/cron/weekly_flakiness_report', weekly.PrepareWeeklyFlakinessReport),
  ])

  @mock.patch.object(time_util, 'GetPSTNow')
  @mock.patch.object(component, 'WeeklyReport')
  def testGet(self, mock_service, mock_date):
    mock_date.return_value = datetime.datetime(2018, 1, 10, 0, 0, 0)
    _ = self.test_app.get(
        '/cron/weekly_flakiness_report',
        headers={'X-AppEngine-Cron': 'true'},
    )
    self.assertEqual(mock.call(1, 2018), mock_service.call_args)

  @mock.patch.object(time_util, 'GetPSTNow')
  @mock.patch.object(component, 'WeeklyReport')
  def testGetFuture(self, mock_service, mock_date):
    mock_date.return_value = datetime.datetime(2018, 1, 4, 0, 0, 0)
    with self.assertRaises(Exception):
      _ = self.test_app.get(
          '/cron/weekly_flakiness_report?year=2018&week=40',
          headers={'X-AppEngine-Cron': 'true'},
      )
    self.assertFalse(mock_service.call_args)

  @mock.patch.object(time_util, 'GetPSTNow')
  @mock.patch.object(component, 'WeeklyReport')
  def testGetNonCron(self, mock_service, mock_date):
    mock_date.return_value = datetime.datetime(2018, 1, 4, 0, 0, 0)
    with self.assertRaises(Exception):
      _ = self.test_app.get('/cron/weekly_flakiness_report')
    self.assertFalse(mock_service.call_args)
