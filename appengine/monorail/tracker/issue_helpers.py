# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Helpers for common tasks around handling issues."""

from features import hotlist_helpers
from tracker import tracker_constants
from tracker import tracker_helpers


def _ComputeBackToListURL(mr, issue, config, hotlist, services):
  """Construct a URL to return the user to the place that they came from."""
  if hotlist:
    return hotlist_helpers.GetURLOfHotlist(mr.cnxn, hotlist, services.user)
  back_to_list_url = None
  if not tracker_constants.JUMP_RE.match(mr.query):
    back_to_list_url = tracker_helpers.FormatIssueListURL(
        mr, config, cursor='%s:%d' % (issue.project_name, issue.local_id))

  return back_to_list_url
