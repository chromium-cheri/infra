# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Redirect and index endpoints for the issue flipper.

Summary of classes:
  FlipperNext: Compute and redirect to next issue in list.
  FlipperPrev: Compute and redirect to previous issue in list.
  FlipperIndex: Return JSON of the current issue index.
"""

import settings
from businesslogic import work_env
from features import features_bizobj
from features import hotlist_helpers
from framework import exceptions
from framework import framework_helpers
from framework import jsonfeed
from framework import servlet
from framework import urls
from services import features_svc
from tracker import tracker_bizobj
from tracker import tracker_constants
from tracker import issue_helpers


class FlipperBase(servlet.Servlet):

  # pylint: disable=unused-argument
  # pylint: disable=arguments-differ
  def get(self, project_name=None, viewed_username=None, hotlist_id=None):
    self.HandleRequest(self.mr)

  def FlipToAdjacent(self, mr, next_issue):
    with work_env.WorkEnv(mr, self.services) as we:
      current_issue = we.GetIssueByLocalID(mr.project_id, mr.local_id,
                                           use_cache=False)
      hotlist_id = mr.GetIntParam('hotlist_id')

      try:
        url = _GetAdjacentUrl(mr, we, current_issue, hotlist_id=hotlist_id,
                              next_issue=next_issue)
      except exceptions.NoSuchIssueException:
        try:
          # TODO(CL): DRY this up with hotlist fetch below
          hotlist = self.services.features.GetHotlist(mr.cnxn, hotlist_id)
        except features_svc.NoSuchHotlistException:
          hotlist = None
        config = we.GetProjectConfig(mr.project_id)
        url = issue_helpers._ComputeBackToListURL(mr, current_issue, config,
                                                  hotlist, self.services)

    self.redirect(url)


class FlipperNext(FlipperBase):
  def HandleRequest(self, mr):
    self.FlipToAdjacent(mr, next_issue=True)


class FlipperPrev(FlipperBase):
  def HandleRequest(self, mr):
    self.FlipToAdjacent(mr, next_issue=False)


def _GetAdjacentUrl(mr, we, issue, hotlist_id=None, next_issue=False):
  """Compute next or previous URL given URL params of current issue."""
  adj_issue = GetAdjacentIssue(mr, we, issue, hotlist_id=hotlist_id,
      next_issue=next_issue)
  path = '/p/%s%s' % (adj_issue.project_name, urls.ISSUE_DETAIL)
  return framework_helpers.FormatURL(mr, path, id=adj_issue.local_id)


def GetAdjacentIssue(mr, we, issue, hotlist_id=None, next_issue=False):
  """Compute next or previous issue given params of current issue."""
  if hotlist_id:
    hotlist = we.services.features.GetHotlist(mr.cnxn, hotlist_id)
    prev_iid, cur_index, next_iid, total_count = _GetHotlistPosition(mr, we.services, issue, hotlist)
  else:
    (prev_iid, cur_index, next_iid, total_count
        ) = we.FindIssuePositionInSearch(issue)
  iid = next_iid if next_issue else prev_iid
  return we.services.issue.GetIssue(mr.cnxn, iid)


class FlipperIndex(jsonfeed.JsonFeed):
  """Return a JSON object of an issue's index in search.

  This is a distinct JSON endpoint because it can be expensive to compute.
  """

  def HandleRequest(self, mr):
    hotlist_id = mr.GetIntParam('hotlist_id')
    with work_env.WorkEnv(mr, self.services) as we:
      if not _ShouldShowFlipper(mr, self.services):
        return {}
      issue = we.GetIssueByLocalID(mr.project_id, mr.local_id, use_cache=False)
      if hotlist_id:
        hotlist = self.services.features.GetHotlist(mr.cnxn, hotlist_id)

        in_hotlist = features_bizobj.IssueIsInHotlist(hotlist, issue.issue_id)
        can_view_hotlist = permissions.CanViewHotlist(mr.auth.effective_ids, hotlist)
        if not (in_hotlist and can_view_hotlist):
          # TODO(CL): what's the best way to handle this?
          raise 'nooooooooooooooo'

        (prev_iid, cur_index, next_iid, total_count
            ) = _GetHotlistPosition(mr, self.services, issue, hotlist)
      else:
        (prev_iid, cur_index, next_iid, total_count
            ) = we.FindIssuePositionInSearch(issue)

    return {
      'prev_iid': prev_iid,
      'cur_index': cur_index,
      'next_iid': next_iid,
      'total_count': total_count,
    }


def _ShouldShowFlipper(mr, services):
  """Return True if we should show the flipper."""

  # Check if the user entered a specific issue ID of an existing issue.
  if tracker_constants.JUMP_RE.match(mr.query):
    return False

  # Check if the user came directly to an issue without specifying any
  # query or sort.  E.g., through crbug.com.  Generating the issue ref
  # list can be too expensive in projects that have a large number of
  # issues.  The all and open issues cans are broad queries, other
  # canned queries should be narrow enough to not need this special
  # treatment.
  if (not mr.query and not mr.sort_spec and
      mr.can in [tracker_constants.ALL_ISSUES_CAN,
                 tracker_constants.OPEN_ISSUES_CAN]):
    num_issues_in_project = services.issue.GetHighestLocalID(
        mr.cnxn, mr.project_id)
    if num_issues_in_project > settings.threshold_to_suppress_prev_next:
      return False

  return True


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
