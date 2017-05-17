# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Helper functions and classes used by the hotlist pages."""

import collections
import logging

from features import features_constants
from framework import framework_views
from framework import framework_helpers
from framework import sorting
from framework import table_view_helpers
from framework import timestr
from framework import paginate
from framework import permissions
from framework import urls
from services import user_svc
from tracker import tracker_bizobj
from tracker import tracker_constants
from tracker import tracker_helpers
from tracker import tablecell


# Constant to keep this consistent to prevent information leakage.
_INVALID_HOTLISTS_FMTSTR = 'Invalid hotlist(s) specified: %s'


# Type to hold a HotlistRef
HotlistRef = collections.namedtuple('HotlistRef', 'user_id, hotlist_name')


def GetSortedHotlistIssues(
    mr, hotlist_issues, issues_list, harmonized_config, profiler, services):
  with profiler.Phase('Checking issue permissions and getting ranks'):

    allowed_issues = FilterIssues(mr, issues_list, services)
    allowed_iids = [issue.issue_id for issue in allowed_issues]
    # The values for issues in a hotlist are specific to the hotlist
    # (rank, adder, added) without invalidating the keys, an issue will retain
    # the rank value it has in one hotlist when navigating to another hotlist.
    sorting.InvalidateArtValuesKeys(
        mr.cnxn, [issue.issue_id for issue in allowed_issues])
    sorted_ranks = sorted(
        [hotlist_issue.rank for hotlist_issue in hotlist_issues if
         hotlist_issue.issue_id in allowed_iids])
    friendly_ranks = {
        rank: friendly for friendly, rank in enumerate(sorted_ranks, 1)}
    issue_adders = framework_views.MakeAllUserViews(
        mr.cnxn, services.user, [hotlist_issue.adder_id for
                                 hotlist_issue in hotlist_issues])
    hotlist_issues_context = {
        hotlist_issue.issue_id: {'issue_rank':
                                 friendly_ranks[hotlist_issue.rank],
                                 'adder_id': hotlist_issue.adder_id,
                                 'date_added': timestr.FormatAbsoluteDate(
                                     hotlist_issue.date_added),
                                 'note': hotlist_issue.note}
        for hotlist_issue in hotlist_issues if
        hotlist_issue.issue_id in allowed_iids}

  with profiler.Phase('Making user views'):
    issues_users_by_id = framework_views.MakeAllUserViews(
        mr.cnxn, services.user,
        tracker_bizobj.UsersInvolvedInIssues(allowed_issues or []))
    issues_users_by_id.update(issue_adders)

  with profiler.Phase('Sorting issues'):
    sortable_fields = tracker_helpers.SORTABLE_FIELDS.copy()
    sortable_fields.update(
        {'rank': lambda issue: hotlist_issues_context[
            issue.issue_id]['issue_rank'],
         'adder': lambda issue: hotlist_issues_context[
             issue.issue_id]['adder_id'],
         'added': lambda issue: hotlist_issues_context[
             issue.issue_id]['date_added'],
         'note': lambda issue: hotlist_issues_context[
             issue.issue_id]['note']})
    sortable_postproc = tracker_helpers.SORTABLE_FIELDS_POSTPROCESSORS.copy()
    sortable_postproc.update(
        {'adder': lambda user_view: user_view.email,
        })
    if not mr.sort_spec:
      mr.sort_spec = 'rank'
    sorted_issues = sorting.SortArtifacts(
        mr, allowed_issues, harmonized_config, sortable_fields,
        sortable_postproc,
        users_by_id=issues_users_by_id, tie_breakers=['rank', 'id'])
    return sorted_issues, hotlist_issues_context, issues_users_by_id


def CreateHotlistTableData(mr, hotlist_issues, profiler, services):
  """Creates the table data for the hotlistissues table."""
  with profiler.Phase('getting stars'):
    starred_iid_set = set(services.issue_star.LookupStarredItemIDs(
        mr.cnxn, mr.auth.user_id))

  with profiler.Phase('Computing col_spec'):
    mr.ComputeColSpec(mr.hotlist)

  issues_list = services.issue.GetIssues(
        mr.cnxn,
        [hotlist_issue.issue_id for hotlist_issue in hotlist_issues])
  with profiler.Phase('Getting config'):
    hotlist_issues_project_ids = GetAllProjectsOfIssues(
        [issue for issue in issues_list])
    is_cross_project = len(hotlist_issues_project_ids) > 1
    config_list = GetAllConfigsOfProjects(
        mr.cnxn, hotlist_issues_project_ids, services)
    harmonized_config = tracker_bizobj.HarmonizeConfigs(config_list)

  (sorted_issues, hotlist_issues_context,
   issues_users_by_id) = GetSortedHotlistIssues(
       mr, hotlist_issues, issues_list, harmonized_config, profiler, services)

  with profiler.Phase("getting related issues"):
    related_iids = set()
    results_needing_related = sorted_issues
    lower_cols = mr.col_spec.lower().split()
    for issue in results_needing_related:
      if 'blockedon' in lower_cols:
        related_iids.update(issue.blocked_on_iids)
      if 'blocking' in lower_cols:
        related_iids.update(issue.blocking_iids)
      if 'mergedinto' in lower_cols:
        related_iids.add(issue.merged_into)
    related_issues_list = services.issue.GetIssues(
        mr.cnxn, list(related_iids))
    related_issues = {issue.issue_id: issue for issue in related_issues_list}

  with profiler.Phase('building table'):
    context_for_all_issues = {
        issue.issue_id: hotlist_issues_context[issue.issue_id]
                              for issue in sorted_issues}

    column_values = table_view_helpers.ExtractUniqueValues(
        mr.col_spec.lower().split(), sorted_issues, issues_users_by_id,
        harmonized_config, related_issues,
        hotlist_context_dict=context_for_all_issues)
    unshown_columns = table_view_helpers.ComputeUnshownColumns(
        sorted_issues, mr.col_spec.split(), harmonized_config,
        features_constants.OTHER_BUILT_IN_COLS)
    pagination = paginate.ArtifactPagination(
        mr, sorted_issues, mr.num,
        GetURLOfHotlist(mr.cnxn, mr.hotlist, services.user), len(sorted_issues))

    sort_spec = '%s %s %s' % (
        mr.group_by_spec, mr.sort_spec, harmonized_config.default_sort_spec)

    table_data = _MakeTableData(
        pagination.visible_results, starred_iid_set,
        mr.col_spec.lower().split(), mr.group_by_spec.lower().split(),
        issues_users_by_id, tablecell.CELL_FACTORIES, related_issues,
        harmonized_config, context_for_all_issues, mr.hotlist_id, sort_spec)

  table_related_dict = {
      'column_values': column_values, 'unshown_columns': unshown_columns,
      'pagination': pagination, 'is_cross_project': is_cross_project }
  return table_data, table_related_dict


def _MakeTableData(issues, starred_iid_set, lower_columns,
                   lower_group_by, users_by_id, cell_factories,
                   related_issues, config, context_for_all_issues,
                   hotlist_id, sort_spec):
  """Returns data from MakeTableData after adding additional information."""
  table_data = table_view_helpers.MakeTableData(
      issues, starred_iid_set, lower_columns, lower_group_by,
      users_by_id, cell_factories, lambda issue: issue.issue_id,
      related_issues, config, context_for_all_issues)

  for row, art in zip(table_data, issues):
    row.issue_id = art.issue_id
    row.local_id = art.local_id
    row.project_name = art.project_name
    row.project_url = framework_helpers.FormatURL(
        None, '/p/%s' % row.project_name)
    row.issue_ref = '%s:%d' % (art.project_name, art.local_id)
    row.issue_clean_url = tracker_helpers.FormatRelativeIssueURL(
        art.project_name, urls.ISSUE_DETAIL, id=art.local_id)
    row.issue_ctx_url = tracker_helpers.FormatRelativeIssueURL(
        art.project_name, urls.ISSUE_DETAIL,
        id=art.local_id, sort=sort_spec, hotlist_id=hotlist_id)

  return table_data


def FilterIssues(mr, issues, services):
  """Return a list of issues that the user is allowed to view."""
  allowed_issues = []
  project_ids = GetAllProjectsOfIssues(issues)
  issue_projects = services.project.GetProjects(mr.cnxn, project_ids)
  configs_by_project_id = services.config.GetProjectConfigs(
      mr.cnxn, project_ids)
  perms_by_project_id = {
      pid: permissions.GetPermissions(
          mr.auth.user_pb, mr.auth.effective_ids, p)
      for pid, p in issue_projects.items()}
  for issue in issues:
    if (mr.can == 1) or not issue.closed_timestamp:
      issue_project = issue_projects[issue.project_id]
      config = configs_by_project_id[issue.project_id]
      perms = perms_by_project_id[issue.project_id]
      granted_perms = tracker_bizobj.GetGrantedPerms(
          issue, mr.auth.effective_ids, config)
      permit_view = permissions.CanViewIssue(
          mr.auth.effective_ids, perms,
          issue_project, issue, granted_perms=granted_perms)
      if permit_view:
        allowed_issues.append(issue)

  return allowed_issues


def GetAllConfigsOfProjects(cnxn, project_ids, services):
  """Returns a list of configs for the given list of projects."""
  config_dict = services.config.GetProjectConfigs(cnxn, project_ids)
  config_list = [config_dict[project_id] for project_id in project_ids]
  return config_list


def GetAllProjectsOfIssues(issues):
  """Returns a list of all projects that the given issues are in."""
  project_ids = set()
  for issue in issues:
    project_ids.add(issue.project_id)
  return project_ids


def MembersWithoutGivenIDs(hotlist, exclude_ids):
  """Return three lists of member user IDs, with exclude_ids not in them."""
  owner_ids = [user_id for user_id in hotlist.owner_ids
               if user_id not in exclude_ids]
  editor_ids = [user_id for user_id in hotlist.editor_ids
                   if user_id not in exclude_ids]
  follower_ids = [user_id for user_id in hotlist.follower_ids
                     if user_id not in exclude_ids]

  return owner_ids, editor_ids, follower_ids


def MembersWithGivenIDs(hotlist, new_member_ids, role):
  """Return three lists of member IDs with the new IDs in the right one.

  Args:
    hotlist: Hotlist PB for the project to get current members from.
    new_member_ids: set of user IDs for members being added.
    role: string name of the role that new_member_ids should be granted.

  Returns:
    Three lists of member IDs with new_member_ids added to the appropriate
    list and removed from any other role.

  Raises:
    ValueError: if the role is not one of owner, committer, or contributor.
  """
  owner_ids, editor_ids, follower_ids = MembersWithoutGivenIDs(
      hotlist, new_member_ids)

  if role == 'owner':
    owner_ids.extend(new_member_ids)
  elif role == 'editor':
    editor_ids.extend(new_member_ids)
  elif role == 'follower':
    follower_ids.extend(new_member_ids)
  else:
    raise ValueError()

  return owner_ids, editor_ids, follower_ids


def GetURLOfHotlist(cnxn, hotlist, user_service, url_for_token=False):
    """Determines the url to be used to access the given hotlist.

    Args:
      cnxn: connection to SQL database
      hotlist: the hotlist_pb
      user_service: interface to user data storage
      url_for_token: if true, url returned will use user's id
        regardless of their user settings, for tokenization.

    Returns:
      The string url to be used when accessing this hotlist.
    """
    if not hotlist.owner_ids:  # Should never happen.
      logging.error('Unowned Hotlist: id:%r, name:%r', hotlist.hotlist_id,
                                                       hotlist.name)
      return ''
    owner_id = hotlist.owner_ids[0]  # only one owner allowed
    owner = user_service.GetUser(cnxn, owner_id)
    if owner.obscure_email or url_for_token:
      return '/u/%d/hotlists/%s' % (owner_id, hotlist.name)
    return (
        '/u/%s/hotlists/%s' % (
            owner.email, hotlist.name))


def RemoveHotlist(cnxn, hotlist_id, services):
  """Removes the given hotlist from the database.
    Args:
      hotlist_id: the id of the hotlist to be removed.
      services: interfaces to data storage.
  """
  services.hotlist_star.ExpungeStars(cnxn, hotlist_id)
  services.user.DeleteHotlistFromHistory(cnxn, hotlist_id)
  services.features.DeleteHotlist(cnxn, hotlist_id)


# The following are used by the issue entry page (issueentry.py).


def DisambiguateParsedHotlistRefs(mr, parsed_hotlist_refs, services):
  """Disambiguates [ParsedHotlistRef,..] to ([HotlistRef,..], {uid: email,..})
  
  Disambiguates a list of potentially ambiguous ParsedHotlistRefs tuples
  (user_email, hotlist_name), converts them into unambigious HotlistRef tuples
  (user_id, hotlist_name), and returns the latter along with a dictionary
  mapping the looked-up user IDs to e-mails.

  On detecting an invalid ref, an empty list and dictionary are returned.

  Args:
    mr: MonorailRequest object
    parsed_hotlist_refs: a list of ParsedHotlistRef namedtuples
    services: the services object

  Returns:
    A two-tuple consisting of:
      1) A list of HotlistRef namedtuples, all of them unambigious
      2) A dictionary mapping the user IDs of the owners of the hotlists to
         their e-mails; this is so that it doesn't have to be recomputed again
         later.
  """
  hotlist_user_emails = {ref.user_email
      for ref in parsed_hotlist_refs}
  ambiguous_refs = None in hotlist_user_emails
  if ambiguous_refs:
    hotlist_user_emails.discard(None)
    hotlist_user_emails.add(
        services.user.LookupUserEmail(mr.cnxn, mr.auth.user_id))
  try:
    hotlist_emails_to_uids = services.user.LookupUserIDs(
        mr.cnxn, hotlist_user_emails)
  except user_svc.NoSuchUserException:
    mr.errors.hotlists = 'Invalid hotlist owner(s).'
    return ([], {})
  if ambiguous_refs:
    hotlist_emails_to_uids[None] = mr.auth.user_id
  hotlist_refs = []
  for ref in parsed_hotlist_refs:
    hotlist_refs.append(
        HotlistRef(hotlist_emails_to_uids[ref.user_email],
                   ref.hotlist_name))
  if ambiguous_refs:
    del hotlist_emails_to_uids[None]

  hotlist_uids_to_emails = {v: k
                            for k,v in hotlist_emails_to_uids.iteritems()}

  return hotlist_refs, hotlist_uids_to_emails


def BinHotlistNamesByUID(hotlist_refs):
  """Bins the hotlist names in a list of HotlistRefs by user ID.

  Args:
    hotlist_refs: a list of HotlistRefs

  Returns:
    A dictionary that maps from a user ID to a bin (list) of hotlist names
    owned by that user.
  """
  binned_hotlist_names = collections.defaultdict(list)
  for ref in hotlist_refs:
    binned_hotlist_names[ref.user_id].append(ref.hotlist_name)
  return binned_hotlist_names


def HotlistNamesByUIDToHotlistPBs(mr, binned_hotlist_names,
                                   uids_to_emails, services):
  """Converts hotlist names binned by user ID to a list of hotlist PBs.
  
  Takes a dictionary mapping from user IDs to a list of hotlist names (owned by
  that user) ->
  verifies that the user(s) actually own the hotlists in their bin,
  and if this verification passes ->
  looks up and returns the hotlist protobufs referred to in the input.
  
  Args:
    mr: the MonorailRequest object
    binned_hotlist_names: a dictionary {uid: [hname, ...], ...}, as returned by
                          BinHotlistNamesByUID
    uids_to_emails: a mapping from the user IDs of the users in
                    binned_hotlist_names to their e-mail addresses, as returned
                    by DisambiguateParsedHotlistRefs; required for constructing
                    a descriptive error message
    services: the services object

  Returns:
    If the input is valid - that is, if all the hotlists in a given user ID's
    bin actually belong to that user - then return a list of the hotlist
    protobuf objects named in the input.

    If not, signal a hotlists error in mr, and return an empty list.
  """
  # uid_to_hotlist_pbs_by_name is a
  # dict of dicts: {uid: {hotlist_name: hotlist_pb, ...},
  #                 uid: ...}
  uid_to_hotlist_pbs_by_name = collections.defaultdict(dict)
  for uid in binned_hotlist_names.keys():
    for hotlist_pb in services.features.GetHotlistsByUserID(mr.cnxn, uid):
      uid_to_hotlist_pbs_by_name[uid][hotlist_pb.name] = hotlist_pb
  # Validate that all the specified lists actually exist in that
  # user's hotlists.
  hotlist_pbs = []
  invalid_hotlists = []
  for uid, hotlist_names in binned_hotlist_names.iteritems():
    for hname in hotlist_names:
      if hname not in uid_to_hotlist_pbs_by_name[uid].keys():
        invalid_hotlists.append('%s:%s' % (uids_to_emails[uid], hname))
      else:
        hotlist_pbs.append(uid_to_hotlist_pbs_by_name[uid][hname])
  # There is a question of permissions here; we presumably don't
  # want to leak information about whether user U has an hotlist H
  # if H is hidden to the logged-in user. So the error message specifying
  # that H does not exist has to be identical to the one saying that the
  # logged-in user doesn't have permission to view H; any difference would
  # allow an attacker to know H exists, and belongs to U.
  if invalid_hotlists:
    mr.errors.hotlists = _INVALID_HOTLISTS_FMTSTR % ', '.join(invalid_hotlists)
    return []
  return hotlist_pbs


def CheckHotlistPermissions(mr, hotlist_pbs, uids_to_emails):
  """Check that the logged-in user can at least edit the given hotlists.
  
  If not, signal a hotlists error in mr.

  Args:
    mr: the MonorailRequest object
    hotlist_pbs: a list of hotlist protobufs
    uids_to_emails: a mapping from the user IDs of the users to their e-mail
                  addresses, as returned by DisambiguateParsedHotlistRefs;
                  required for constructing a descriptive error message

  Returns:
    Nothing; this function is invoked purely for its side-effects.
  """
  cannot_see = []
  cannot_edit = []
  for hotlist in hotlist_pbs:
    if not permissions.CanEditHotlist(mr.auth.effective_ids, hotlist):
      if not permissions.CanViewHotlist(mr.auth.effective_ids, hotlist):
        cannot_see.append('%s:%s' %
            (uids_to_emails[hotlist.owner_ids[0]], hotlist.name))
      else:
        cannot_edit.append('%s:%s' %
            (uids_to_emails[hotlist.owner_ids[0]], hotlist.name))
  if cannot_edit:
    mr.errors.hotlists = (
        'You cannot edit the following hotlist(s): %s' % ', '.join(cannot_edit))
  if cannot_see:
    errstr = _INVALID_HOTLISTS_FMTSTR % ', '.join(cannot_see)
    if cannot_edit:
      mr.errors.hotlists = '%s; %s' % (mr.errors.hotlists, errstr)
    else:
      mr.errors.hotlists = errstr
