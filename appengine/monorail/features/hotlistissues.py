
# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Classes that implement the hotlistissues page and related forms."""

from third_party import ezt

import settings

from features import hotlist_views
from features import features_bizobj
from framework import servlet
from framework import permissions
from framework import paginate
from framework import framework_views
from framework import framework_helpers
from framework import table_view_helpers
from framework import template_helpers
from framework import urls
from framework import xsrf
from services import features_svc
from tracker import tablecell
from tracker import tracker_bizobj
from tracker import tracker_helpers


class HotlistIssues(servlet.Servlet):
  """HotlistIssues is a page that shows the issues of one hotlist."""

  _PAGE_TEMPLATE = 'features/hotlist-issues-page.ezt'

  def AssertBasePermission(self, mr):
    """Check that the user has permission to even visit this page."""
    super(HotlistIssues, self).AssertBasePermission(mr)
    try:
      hotlist = self._GetHotlist(mr)
    except features_svc.NoSuchHotlistException:
      return
    permit_view = permissions.CanViewHotlist(mr.auth.effective_ids, hotlist)
    if not permit_view:
      raise permissions.PermissionException(
        'User is not allowed to view this hotlist')

  def GatherPageData(self, mr):
    """Build up a dictionary of data values to use when rendering the page.

    Args:
      mr: commonly usef info parsed from the request.

    Returns:
      Dict of values used by EZT for rendering the page.
    """
    with self.profiler.Phase('getting hotlist'):
      if mr.hotlist_id is None:
        self.abort(404, 'no hotlist specified')

    with self.profiler.Phase('getting stars'):
      starred_iid_set = set(self.services.issue_star.LookupStarredItemIDs(
          mr.cnxn, mr.auth.user_id))

    with self.profiler.Phase('computing col_spec'):
      mr.ComputeColSpec(mr.hotlist)
      # NOTE: ComputeColSpec takes config but only calls config.default_col_spec
      # hotlists are not configs but have a default_col_spec
      # TODO(jojwang): set hotlist's default_col_spec somewhere, this is
      # temporarily set in hotlist pb

    related_issues = []
    # TODO(jojwang): Do I need this? Would related_issues be relevant when
    # I'm only displaying a list of issues? also, can't find where they are
    # being used in the projects' issue lists

    hotlist_issues = mr.hotlist.iid_rank_pairs
    # list of HotlistIssues, not Issues
    if hotlist_issues:  # if hotlist has issues
      hotlist_has_any_issues = True
      issues = self.services.issue.GetIssues(
          mr.cnxn,
          [hotlist_issue.issue_id for hotlist_issue in hotlist_issues])
      with self.profiler.Phase('Getting config'):
        hotlist_issues_project_ids = self.GetAllProjectsOfIssues(
            [issue for issue in issues])
        config_list = self.GetAllConfigsOfProjects(
            mr.cnxn, hotlist_issues_project_ids)
        harmonized_config = tracker_bizobj.HarmonizeConfigs(config_list)

      issues_users_by_id = framework_views.MakeAllUserViews(
          mr.cnxn, self.services.user,
          tracker_bizobj.UsersInvolvedInIssues(issues or []))
      # TODO(jojwang): add UsersInvolvedInProjects?
    else:
      issues = []
      harmonized_config = tracker_bizobj.MakeDefaultProjectIssueConfig(None)
      issues_users_by_id = {}
      hotlist_has_any_issues = False

    pagination = paginate.ArtifactPagination(
        mr, [issue.issue_id for issue in issues], 100,
        urls.HOTLIST_ISSUES, len(issues))
    # TODO(jojwang): these are temp values,
    # eg. replace 100 with 'default_items_per_page'

    with self.profiler.Phase('building table'):
      page_data = self.GetTableViewData(
          mr, issues, harmonized_config,
          issues_users_by_id, starred_iid_set, related_issues)

    with self.profiler.Phase('making page perms'):
      owner_permissions = permissions.CanAdministerHotlist(
          mr.auth.effective_ids, mr.hotlist)
      editor_permissions = permissions.CanEditHotlist(
          mr.auth.effective_ids, mr.hotlist)

    # Note: The HotlistView is created and returned in servlet.py
    page_data.update({'owner_permissions': owner_permissions,
                      'editor_permissions': editor_permissions,
                      'pagination': pagination,
                      'hotlist_has_any_issues': ezt.boolean(
                          hotlist_has_any_issues),
                      'issue_tab_mode': 'issueList',
                      'grid_mode': ezt.boolean(False),
                      'set_star_token': xsrf.GenerateToken(
                          mr.auth.user_id, '/u/%s/hotlsits/%d%s.do' % (
                              mr.viewed_username, mr.hotlist_id,
                              urls.ISSUE_SETSTAR_JSON)),
                      'colspec': mr.col_spec,})
    return page_data
  # TODO(jojwang): implement grid_mode and update page_date; grid_mode will not
  # always be False
  # TODO(jojwang): implement peek issue on hover, implement starring issues

  def _GetHotlist(self, mr):
    """Retrieve the current hotlist."""
    if mr.hotlist_id is None:
      return None
    try:
      hotlist = self.services.features.GetHotlist( mr.cnxn, mr.hotlist_id)
    except features_svc.NoSuchHotlistException:
      self.abort(404, 'hotlist not found')
    return hotlist

  def GetAllProjectsOfIssues(self, issues):
    project_ids = set()
    for issue in issues:
      project_ids.add(issue.project_id)
    return project_ids

  def GetAllConfigsOfProjects(self, cnxcn, project_ids):
    config_dict = self.services.config.GetProjectConfigs(cnxcn, project_ids)
    config_list = [config_dict[project_id] for project_id in project_ids]
    return config_list

  def GetCellFactories(self):
    return tablecell.CELL_FACTORIES

  def GetTableViewData(
      self, mr, issues, config, users_by_id,
      starred_iid_set, related_issues):
    """EZT template values to render a Table View of issues.

    Args:

    Returns:
    """
    columns = mr.col_spec.split()
    ordered_columns = [template_helpers.EZTItem(col_index=i, name=col)
                       for i, col in enumerate(columns)]
    lower_columns = mr.col_spec.lower().split()
    lower_group_by = mr.group_by_spec.lower().split()
    table_data = _MakeTableData(
        issues, starred_iid_set, lower_columns, lower_group_by, users_by_id,
        self.GetCellFactories(), related_issues, config)
    column_values = table_view_helpers.ExtractUniqueValues(
        lower_columns, issues, users_by_id, config)
    # TODO(jojwang): implement unshown columns
    # TODO(jojwang): unshown_columns = table_view_helpers.ComputeUnshownColumns(
    #    issues, columns, config, feature_constants.OTHER_BUILT_IN_COLS)
    print column_values
    table_view_data = {
        'table_data': table_data,
        'column_values': column_values,
        'panels': [template_helpers.EZTItem(ordered_columns=ordered_columns)],
        'cursor': mr.cursor or mr.preview,
        'preview': mr.preview,
        'default_colspec': mr.col_spec,
        'default_results_per_page': 10,
        'csv_link': framework_helpers.FormatURL(mr, 'csv'),
        'preview_on_hover': (
            settings.enable_quick_edit and mr.auth.user_pb.preview_on_hover),
        }
    # TODO(jojwang): default_colspec is temporary
    # define default_col_spec somewhere and pass it in here

    return table_view_data

def _MakeTableData(issues, starred_iid_set, lower_columns,
                   lower_group_by, users_by_id, cell_factories,
                   related_issues, config):
  table_data = table_view_helpers.MakeTableData(
      issues, starred_iid_set, lower_columns, lower_group_by,
      users_by_id, cell_factories, lambda issue: issue.issue_id,
      related_issues, config)

  for row, art in zip(table_data, issues):
    row.local_id = art.local_id
    row.project_name = art.project_name
    row.issue_ref = '%s:%d' % (art.project_name, art.local_id)
    row.issue_url = tracker_helpers.FormatRelativeIssueURL(
        art.project_name, urls.ISSUE_DETAIL, id=art.local_id)

  return table_data
