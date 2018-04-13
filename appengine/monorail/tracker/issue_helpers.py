# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Helpers for common tasks around handling issues."""

from features import hotlist_helpers
from tracker import tracker_constants
from tracker import tracker_helpers


def ComputeBackToListURL(mr, issue, config, hotlist, services):
  """Construct a URL to return the user to the place that they came from."""
  if hotlist:
    return hotlist_helpers.GetURLOfHotlist(mr.cnxn, hotlist, services.user)
  back_to_list_url = None
  if not tracker_constants.JUMP_RE.match(mr.query):
    back_to_list_url = tracker_helpers.FormatIssueListURL(
        mr, config, cursor='%s:%d' % (issue.project_name, issue.local_id))

  return back_to_list_url


# TODO(CL): Unit test this
def GetAdjacentIssue(work_env, issue, hotlist=None, next_issue=False):
  """Compute next or previous issue given params of current issue.

  Args:
    work_env: A WorkEnv instance.
    issue: The current issue (from which to compute prev/next).
    hotlist (optional): The current hotlist.
    next_issue (bool): If True, return next, issue, else return previous issue.

  Returns:
    The adjacent issue.
  """
  if hotlist:
    (prev_iid, cur_index, next_iid, total_count
        ) = work_env.GetIssuePositionInHotlist(issue, hotlist)
  else:
    (prev_iid, cur_index, next_iid, total_count
        ) = work_env.FindIssuePositionInSearch(issue)
  iid = next_iid if next_issue else prev_iid
  return work_env.services.issue.GetIssue(work_env.mr.cnxn, iid)

