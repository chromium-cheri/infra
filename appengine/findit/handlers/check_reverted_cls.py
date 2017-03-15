# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime

from common.base_handler import BaseHandler
from common.base_handler import Permission
from libs import time_util
from model import revert_cl_status
from model.base_suspected_cl import RevertCL
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import suspected_cl_util


# Check 1 day at a time.
_DAYS_TO_CHECK = 1
_FINDIT_USER = 'findit-for-me'


class CheckRevertedCLs(BaseHandler):
  """Checks the final outcome of suspected CLs Findit identified to revert."""

  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):
    midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)

    # Skip 1 day to ensure a CL's results are unlikely still in flux.
    end_date = midnight_today - timedelta(days=1)
    start_date = end_date - timedelta(days=_DAYS_TO_CHECK)

    suspected_cls = WfSuspectedCL.query(
        WfSuspectedCL.identified_time >= start_date,
        WfSuspectedCL.identified < end_date)

    for suspected_cl in suspected_cls:
      revert_cl = suspected_cl.revert_cl

      if not revert_cl and not suspected_cl.can_be_reverted:
        # Findit did not deem this suspected cl as needing revert.
        continue

      repo = suspected_cl.repo_name
      revision = suspected_cl.revision
      change_log = suspected_cl_util.GetCulpritChangeLog(repo, revision)
      original_code_review_url = change_log.code_review_url

      codereview = codereview_util.GetCodeReviewForReview(code_review_url)
      issue_id = codereview_util.GetChangeIdForReview(code_review_url)

      cl_info = codereview.GetClDetails(issue_id)
      reverts = cl_info.reverts

      if revert_cl:  # Findit was first to create a revert cl.
        any_revert_committed = False

        # Check whose revert CL was first commited.
        for revert in reverts:  # Assumes chronological order.
          reverting_user = revert.reverting_user_email
          revert_commits = revert.reverting_cl.commits
          if len(revert_commits):
            any_revert_committed = True

            if _FINDIT_USER in reverting_user:
              # The sheriff used Findit's reverting CL.
              revert_cl.committed_time = revert_commits[0].timestamp
              revert_cl.status = revert_cl_status.COMMITTED
              suspected_cl.put()
              break
            else:
              # A Sheriff used his/her own revert CL.
              revert_cl.status = revert_cl_status.DUPLICATE
              suspected_cl.put()
              break

        # No revert was ever committed. False positive.
        if not any_revert_committed:
          revert_cl.status = revert_cl_status.FALSE_POSITIVE
          suspected_cl.put()

      elif suspected_cl.can_be_reverted:
        # Findit could have created a revert CL, but the sheriff was too fast.
        # Find the first revert that was successfully landed.
        for revert in reverts: 
          revert_commits = revert.reverting_cl.commits
          if len(revert_commits):
            suspected_cl.sheriff_revert_cl_created_time = revert.timestamp
            suspected_cl.put()
            break

      # No revert CL was ever attempted by anyone, no action needed.
