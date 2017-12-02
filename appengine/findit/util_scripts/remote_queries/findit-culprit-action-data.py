# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api

from common.waterfall import failure_type
from libs import analysis_status
from model.wf_suspected_cl import WfSuspectedCL
from model import result_status

CORRECT_STATUSES = [
    result_status.FOUND_CORRECT, result_status.FOUND_CORRECT_DUPLICATE,
    result_status.PARTIALLY_CORRECT_FOUND
]


class GroupStatus(object):
  size = 0
  status = None
  type = None


if __name__ == '__main__':
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')
  start = datetime(2017, 10, 20, 0, 0, 0)
  cursor = None
  more = True

  i = 0
  compile_culprits = 0
  test_culprits = 0
  compile_reverts = 0
  compile_reverts_committed = 0

  while more:
    suspected_cls, cursor, more = WfSuspectedCL.query(
        WfSuspectedCL.updated_time >= start).fetch_page(
            100, start_cursor=cursor)
    i += len(suspected_cls)
    print i

    for cl in suspected_cls:
      if (cl.cr_notification_status != analysis_status.COMPLETED or
          not cl.cr_notification_time):
        continue

      if cl.failure_type == [failure_type.COMPILE]:
        if cl.revert_submission_status == analysis_status.COMPLETED:
          compile_reverts_committed += 1
        elif cl.revert_status == analysis_status.COMPLETED:
          compile_reverts += 1
        else:
          compile_culprits += 1
      elif cl.failure_type == [failure_type.TEST]:
        test_culprits += 1
      else:
        continue

    print 'compile so far', compile_culprits
    print 'test so far', test_culprits
    print 'compile create reverts so far', compile_reverts
    print 'compile commit reverts so far', compile_reverts_committed
    print
