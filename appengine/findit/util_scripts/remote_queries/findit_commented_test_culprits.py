# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Checks the accuracy of test culprits that Findit has comments on."""

from datetime import datetime
import json
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from common.waterfall import failure_type
from infra_api_clients.codereview import codereview_util
from model.suspected_cl_status import CL_STATUS_TO_DESCRIPTION
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import suspected_cl_util


def main():
  # Set up the Remote API to use services on the live App Engine.
  remote_api.EnableRemoteApi(app_id='findit-for-me')

  start = datetime(2017, 10, 1, 0, 0, 0)
  cursor = None
  more = True

  test_results = {}

  while more:
    culprits, cursor, more = WfSuspectedCL.query(
      WfSuspectedCL.cr_notification_time >= start).fetch_page(
            100, start_cursor=cursor)

    for culprit in culprits:
      if culprit.failure_type != [failure_type.TEST]:
        continue

      test_results[culprit.revision] = CL_STATUS_TO_DESCRIPTION.get(
          culprit.status, 'Not triaged')

      culprit_info = suspected_cl_util.GetCulpritInfo(
          'chromium', culprit.revision)

      culprit_change_id = culprit_info['review_change_id']
      culprit_host = culprit_info['review_server_host']

      codereview = codereview_util.GetCodeReviewForReview(culprit_host)

      if not codereview or not culprit_change_id:  # pragma: no cover
        continue

      culprit_cl_info = codereview.GetClDetails(culprit_change_id)
      if not culprit_cl_info:
        continue

      reverts = culprit_cl_info.GetRevertCLsByRevision(culprit.revision)
      if reverts:
        test_results[culprit.revision] = 'reverted'


  print json.dumps(test_results, indent=2)


if __name__ == '__main__':
  main()