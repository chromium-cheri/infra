# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
from datetime import time
from datetime import timedelta

from common.base_handler import BaseHandler
from common.base_handler import Permission
from infra_api_clients.codereview import codereview_util
from libs import time_util
from model import revert_cl_status
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import suspected_cl_util


# Check 1 day at a time.
_DAYS_TO_CHECK = 1
_FINDIT_SERVICE_ACCOUNT = 'findit-for-me'


def _GetPatchsetID(revision, commits):
  for commit in commits:
    if commit.revision == revision:
      return commit.patchset_id
  return None


def _GetRevertsForPatchsetID(patchset_id, reverts):
  reverts_to_check = []
  for revert in reverts:
    if revert.patchset_id == patchset_id:
      reverts_to_check.append(revert)

  # Sort chronologically.
  reverts_to_check = sorted(reverts_to_check, key=lambda x: x.timestamp)
  return reverts_to_check


def _CheckRevertStatusOfSuspectedCL(suspected_cl):
  """Updates suspected_cl with findings about what happend to its revert CL.

  Args:
    suspected_cl (wf_suspected_cl): A WfSuspectedCL entity.

  Returns:
    bool: True if the entity was successfully updated, False if no updates were
        needed, and None if no update could be determined.
  """
  revert_cl = suspected_cl.revert_cl

  if not revert_cl and not suspected_cl.should_be_reverted:
    # Findit did not deem this suspected cl as needing revert. No action needed.
    return False

  repo = suspected_cl.repo_name
  revision = suspected_cl.revision
  change_log = suspected_cl_util.GetCulpritChangeLog(repo, revision)
  original_code_review_url = change_log.code_review_url

  if not original_code_review_url:  # pragma: no cover
    # TODO(lijeffrey): Handle cases a patch was committed without review.
    return None

  codereview = codereview_util.GetCodeReviewForReview(original_code_review_url)
  issue_id = codereview_util.GetChangeIdForReview(original_code_review_url)

  cl_info = codereview.GetClDetails(issue_id)
  commits = cl_info.commits
  reverts = cl_info.reverts

  patchset_id = _GetPatchsetID(revision, commits)
  reverts_to_check = _GetRevertsForPatchsetID(patchset_id, reverts)

  if revert_cl:  # Findit attempted to create a revert cl.
    any_revert_committed = False
    # Check whose revert CL was first commited.
    for revert in reverts_to_check:  # pragma: no branch
      reverting_user = revert.reverting_user_email
      revert_commits = revert.reverting_cl.commits

      if revert_commits:  # pragma: no branch
        any_revert_committed = True
        revert_commit = revert_commits[0]

        if _FINDIT_SERVICE_ACCOUNT in reverting_user:
          # The sheriff used Findit's reverting CL.
          # TODO(lijeffrey): The timestamp in the commit is based on the message
          # and not necessarily the CQ time. Once CQ time is extracted use that
          # for better accuracy.
          revert_cl.committed_time = revert_commit.timestamp
          revert_cl.status = revert_cl_status.COMMITTED
          suspected_cl.put()
          break
        else:
          # A Sheriff used his/her own revert CL.
          revert_cl.status = revert_cl_status.DUPLICATE
          suspected_cl.sheriff_revert_cl_created_time = revert_commit.timestamp
          suspected_cl.put()
          break

    # No revert was ever committed. False positive.
    if not any_revert_committed:
      # TODO(crbug.com/702056): Close the revert CLs that were not used.
      revert_cl.status = revert_cl_status.FALSE_POSITIVE
      suspected_cl.put()

  elif suspected_cl.should_be_reverted:  # pragma: no branch
    # Findit could have created a revert CL, but the sheriff was too fast.
    # Find the first revert that was successfully landed.
    for revert in reverts_to_check:  # pragma: no branch
      revert_commits = revert.reverting_cl.commits
      if revert_commits:  # pragma: no branch
        suspected_cl.sheriff_revert_cl_created_time = revert.timestamp
        suspected_cl.put()
        break

  return True


class CheckRevertedCLs(BaseHandler):
  """Checks the final outcome of suspected CLs Findit identified to revert."""

  PERMISSION_LEVEL = Permission.ADMIN

  def HandleGet(self):  # pragma: no cover
    midnight_today = datetime.combine(time_util.GetUTCNow(), time.min)

    # Skip 1 day to ensure a CL's results are unlikely still in flux.
    end_date = midnight_today - timedelta(days=1)
    start_date = end_date - timedelta(days=_DAYS_TO_CHECK)

    suspected_cls = WfSuspectedCL.query(
        WfSuspectedCL.identified_time >= start_date,
        WfSuspectedCL.identified < end_date)

    for suspected_cl in suspected_cls:
      _CheckRevertStatusOfSuspectedCL(suspected_cl)
