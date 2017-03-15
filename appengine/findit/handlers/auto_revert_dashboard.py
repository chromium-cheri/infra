# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
from datetime import time
from datetime import timedelta

from common.base_handler import BaseHandler
from common.base_handler import Permission
from libs import time_util
from model import revert_cl_status
from model.wf_suspected_cl import WfSuspectedCL


def _GenerateStats(suspected_cls):
  sheriffs_faster = 0
  revert_cls_created = 0
  revert_cls_detected = 0
  revert_cls_reverted = 0
  duplicate_revert_cls = 0
  false_positives = 0
  total_latency = 0

  for suspected_cl in suspected_cls:
    revert_cl = suspected_cl.revert_cl

    if revert_cl:
      # Findit proposed a reverting cl before sheriffs did.
      revert_cls_created += 1
      if revert_cl.status == revert_cl_status.REVERTED:
        # The sheriff committed findit's reverting cl.
        revert_cls_reverted += 1
      elif revert_cl.status == revert_cl_status.DUPLICATE:
        # Findit was correct, but the sheriff made their own revert CL.
        duplicate_revert_cls += 1
      else:
        # False positive.
        false_positives += 1
    elif suspected_cl.can_be_reverted:
      # Findit would have created a revring cl, but the sheriff was faster.
      sheriffs_faster += 1
      time_delta = (
          suspected_cl.identified_time - suspected_cl.sheriff_reverted_time)
      latency = time_delta.total_seconds()
      total_latency += latency
    else:
      # Findit did not try to revert this suspected_cl.
      continue

    revert_cls_detected += 1

  average_latency_behind_sheriffs = (
      total_latency / sheriffs_faster) if sheriffs_faster else 0

  return {
      'revert_cls_detected': revert_cls_detected,
      'revert_cls_created': revert_cls_created,
      'revert_cls_reverted': revert_cls_reverted,
      'duplicate_revert_cls': duplicate_revert_cls,
      'sheriffs_faster': sheriffs_faster,
      'findit_faster': revert_cls_created - false_positives,
      'false_positives': false_positives,
      'average_latency_behind_sheriffs': str(
          timedelta(seconds=round(average_latency_behind_sheriffs, 2))),
  }


class AutoRevertDashboard(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    """Shows the stats of revert CLs created."""

    # Only consider results in the past 7-day window beginning 24 hours ago.
    midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)
    start_date = midnight_today - timedelta(days=8)
    end_date = midnight_today - timedelta(days=1)

    suspected_cls = WfSuspectedCL.query(
        WfSuspectedCL.identified_time >= start_date,
        WfSuspectedCL.identified_time < end_date).fetch()

    data = _GenerateStats(suspected_cls)

    # TODO(lijeffrey): Add date picker UI.
    data['start_date'] = time_util.FormatDatetime(start_date)
    data['end_date'] = time_util.FormatDatetime(end_date)

    return {
        'template': 'auto_revert_dashboard.html',
        'data': data
    }
