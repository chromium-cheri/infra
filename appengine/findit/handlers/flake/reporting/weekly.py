# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import datetime

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from libs import time_util

from services.flake_reporting import component


class PrepareWeeklyFlakinessReport(BaseHandler):
  """Create a report of flakiness by component and test"""

  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    max_report_date = time_util.GetPSTNow() - datetime.timedelta(days=7)
    max_report_year, max_report_week, _ = max_report_date.isocalendar()
    report_year = self.request.get('year', max_report_year)
    report_week = self.request.get('week', max_report_week)
    if report_year < max_report_year or (report_year == max_report_year and
                                         report_week <= max_report_week):
      component.WeeklyReport(report_week, report_year)
      return {'data': 'Report generated', 'return_coude': 200}

    else:
      return {
          'data': 'Cannot run report for current or future week',
          'return_code': 400
      }
