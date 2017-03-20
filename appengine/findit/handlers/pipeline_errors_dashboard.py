# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
from datetime import time
from datetime import timedelta

from common.base_handler import BaseHandler
from common.base_handler import Permission
from common.waterfall import failure_type
from libs import time_util
from model.wf_analysis import WfAnalysis


NOT_AVAILABLE = 'N/A'


def _Serialize(analysis):
  return {
      'master_name': analysis.master_name,
      'builder_name': analysis.builder_name,
      'build_number': analysis.build_number,
      'analysis_type': failure_type.GetDescriptionForFailureType(
          analysis.failure_type),
      'build_start_time': time_util.FormatDatetime(analysis.build_start_time),
  }


class PipelineErrorsDashboard(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    """Lists WfAnalysis entities detected to have been aborted."""
    midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)
    midnight_yesterday = midnight_today - timedelta(days=1)
    midnight_tomorrow = midnight_today + timedelta(days=1)

    start = self.request.get('start_date')
    end = self.request.get('end_date')
    start_date = (datetime.strptime(start, '%Y-%m-%d') if start else
                  midnight_yesterday)
    end_date = (datetime.strptime(end, '%Y-%m-%d') if end else
                midnight_tomorrow)

    if start or not end:  # pragma: no branch
      # If a start date is specified, get everything since then.
      analyses = WfAnalysis.query(
          WfAnalysis.build_start_time >= start_date,
          WfAnalysis.build_start_time < end_date).fetch()
    else:  # pragma: no cover
      # If no start date specified, then get everything up until end_date.
      start_date = None

      analyses = WfAnalysis.query(
          WfAnalysis.build_start_time >= start_date,
          WfAnalysis.build_start_time < end_date).order(
              -WfAnalysis.build_start_time).fetch()

    aborted_analyses = []

    for analysis in analyses:
      if analysis.aborted:
        aborted_analyses.append(_Serialize(analysis))

    data = {
        'start_date': time_util.FormatDatetime(start_date),
        'end_date': time_util.FormatDatetime(end_date),
        'analyses': aborted_analyses,
    }

    return {
        'template': 'pipeline_errors_dashboard.html',
        'data': data
    }
