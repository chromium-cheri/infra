# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Helpers for common tasks around handling issues."""

from businesslogic import work_env
from features import features_bizobj
from features import hotlist_helpers
from framework import exceptions
from framework import framework_helpers
from framework import urls
from services import features_svc
from tracker import tracker_bizobj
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

# TODO(CL): Unit test this (and others)
def GetAdjacentUrl(mr, services, hotlist_id, next_issue):
  """TODO(CL)"""
  with work_env.WorkEnv(mr, services) as we:
    current_issue = we.GetIssueByLocalID(mr.project_id, mr.local_id,
                                         use_cache=False)
    hotlist = None
    if hotlist_id:
      try:
        hotlist = services.features.GetHotlist(mr.cnxn, hotlist_id)
      except features_svc.NoSuchHotlistException:
        pass

    try:
      adj_issue = GetAdjacentIssue(mr, we, current_issue, hotlist=hotlist,
          next_issue=next_issue)
      path = '/p/%s%s' % (adj_issue.project_name, urls.ISSUE_DETAIL)
      url = framework_helpers.FormatURL(mr, path, id=adj_issue.local_id)
    except exceptions.NoSuchIssueException:
      config = we.GetProjectConfig(mr.project_id)
      url = ComputeBackToListURL(mr, current_issue, config, hotlist, services)
  return url


def GetAdjacentIssue(mr, we, issue, hotlist=None, next_issue=False):
  """Compute next or previous issue given params of current issue.

  Args:
    mr: A MonorailRequest.
    we: A WorkEnv.
    issue: The current issue (from which to compute prev/next).
    hotlist (optional): The current hotlist.
    next_issue (bool): If True, return next, issue, else return previous issue.

  Returns:
    The adjacent issue.
  """
  if hotlist:
    prev_iid, cur_index, next_iid, total_count = _GetHotlistPosition(mr, we.services, issue, hotlist)
  else:
    (prev_iid, cur_index, next_iid, total_count
        ) = we.FindIssuePositionInSearch(issue)
  iid = next_iid if next_issue else prev_iid
  return we.services.issue.GetIssue(mr.cnxn, iid)


def _GetHotlistPosition(mr, services, current_issue, hotlist):
  """Get index info of an issue within a hotlist.

  Args:
    mr: commonly used info parsed from the request.
    services: connections to backend services.
    current_issue: the currently viewed issue.
    hotlist: the hotlist this flipper is flipping through.
  """
  issues_list = services.issue.GetIssues(mr.cnxn,
      [item.issue_id for item in hotlist.items])
  project_ids = hotlist_helpers.GetAllProjectsOfIssues(
      [issue for issue in issues_list])
  config_list = hotlist_helpers.GetAllConfigsOfProjects(
      mr.cnxn, project_ids, services)
  harmonized_config = tracker_bizobj.HarmonizeConfigs(config_list)
  (sorted_issues, _hotlist_issues_context,
   _users) = hotlist_helpers.GetSortedHotlistIssues(
       mr, hotlist.items, issues_list, harmonized_config,
       services)
  (prev_iid, cur_index,
   next_iid) = features_bizobj.DetermineHotlistIssuePosition(
       current_issue, [issue.issue_id for issue in sorted_issues])
  total_count = len(sorted_issues)
  return prev_iid, cur_index, next_iid, total_count
