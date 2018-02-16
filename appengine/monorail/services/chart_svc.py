# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""A service for querying data for charts.

Functions for querying the IssueSnapshot table and associated join tables.
"""

from framework import sql


LABELDEF_TABLE_NAME = 'LabelDef'

LABELDEF_COLS = ['id', 'project_id', 'label', 'rank', 'docstring',
    'deprecated']


class ChartService(object):
  """Class for querying chart data."""

  def __init__(self):
    self.labeldef_tbl = sql.SQLTableManager(LABELDEF_TABLE_NAME)

  def queryIssueSnapshots(self, cnxn, unixtime, bucketby, effective_ids,
    project, perms):
    """Queries historical issue counts grouped by Component.

    Args:
      cnxn: A MonorailConnection.
      unixtime: An integer representing the Unix time in seconds.
    """

    if bucketby == 'component':
      chart_sql = CHART_SQL_GROUP_COMPONENTS
    elif bucketby == 'label':
      chart_sql = CHART_SQL_GROUP_LABELS
    else:
      raise ValueError('`bucketby` must be in (component, label)')

    if effective_ids:
      effective_ids_str = ', '.join([
        str(user_id) for user_id in effective_ids
      ])
    else:
      effective_ids_str = ''

    _, user_restricted_label_ids = self.getUserRestrictedLabels(cnxn,
      project=project,
      effective_ids=effective_ids,
      perms=perms)

    if user_restricted_label_ids:
      user_restricted_label_ids = ', '.join(user_restricted_label_ids)
    else:
      user_restricted_label_ids = ''

    # TODO(jeffcarp): Followup: add support for user's query params.
    # TODO(jeffcarp): Disable permissions checking for project owners.
    # TODO(jeffcarp): Handle case where there are issues with no labels.
    # TODO(jeffcarp): Write this with framework/sql classes.

    cursor = cnxn.Execute(chart_sql, [
      effective_ids_str,
      project.project_id,
      ', '.join(user_restricted_label_ids),
      unixtime,
      unixtime,
      project.project_id,
      effective_ids_str,
      effective_ids_str,
    ])

    result = cursor.fetchall()
    cursor.close()
    return result

  def getUserRestrictedLabels(self, cnxn, project, effective_ids, perms):
    """Fetches and returns the user's restricted labels in a project.

    Args:
    Returns:
      all_restricted_label_ids: Every label in the project that begins
        with Restrict-View-*.
      users_restricted_label_ids: A subset of the first return value,
        containing only the labels a user has permissions to view. For
        example, for a Googler this return value would contain
        'Restrict-View-Google'.
    """
    project_restricted_labels = self.labeldef_tbl.Select(cnxn,
      cols=[LABELDEF_COLS[0], LABELDEF_COLS[2]], # Columns ['id', 'label']
      where=[
        ('LOWER(label) LIKE %s', ['restrict-view-%']),
        ('project_id = %s', [project.project_id]),
      ])

    all_restricted_label_ids = set([
      str(x[0]) for x in project_restricted_labels
    ])
    users_restricted_label_ids = set()

    # Build up `users_restricted_label_ids` based on permissions.
    for user_id in effective_ids:

      # TODO(CL): When will these be returned?
      #   Should we blend them into the label perms?
      # extra_perms = permissions.GetExtraPerms(project, user_id)
      # if extra_perms:
      #   todo...

      for label_id, label in project_restricted_labels:
        perm_name = label[len('restrict-view-'):]
        if perms.HasPerm(perm_name, user_id, project):
          users_restricted_label_ids.add(str(label_id))

    return all_restricted_label_ids, users_restricted_label_ids


CHART_SQL_GROUP_COMPONENTS = '''
  SELECT c.path, COUNT(c.id)
  FROM IssueSnapshot snap
  LEFT JOIN IssueSnapshot2Component AS is2c
    ON snap.id = is2c.issuesnapshot_id
  LEFT JOIN ComponentDef c ON is2c.component_id = c.id
  LEFT JOIN IssueSnapshot2Cc AS is2cc
    ON snap.id = is2cc.issuesnapshot_id
    AND is2cc.cc_id IN (%s)
  LEFT JOIN IssueSnapshot2Label AS unfulfilled_restriction
    ON snap.id = unfulfilled_restriction.issuesnapshot_id
    AND unfulfilled_restriction.label_id IN (
      SELECT l.id FROM LabelDef l WHERE l.project_id = %s
      AND LOWER(l.label) LIKE 'restrict-view-%%'
    )
    AND unfulfilled_restriction.label_id NOT IN (%s)
  LEFT JOIN Issue i ON snap.issue_id = i.id
  WHERE snap.period_start <= %s
    AND snap.period_end > %s
    AND snap.project_id = %s
    AND snap.is_open = 1
    AND i.is_spam = 0
    AND (
      snap.reporter_id in (%s)
      OR snap.owner_id in (%s)
      OR is2cc.cc_id IS NOT NULL
      OR unfulfilled_restriction.label_id IS NULL
    )
  GROUP BY c.path
'''

CHART_SQL_GROUP_LABELS = '''
  SELECT l.label, COUNT(l.id)
  FROM IssueSnapshot snap
  LEFT JOIN IssueSnapshot2Label AS is2l
    ON snap.id = is2l.issuesnapshot_id
  LEFT JOIN LabelDef l ON is2l.label_id = l.id
  LEFT JOIN IssueSnapshot2Cc AS is2cc
    ON snap.id = is2cc.issuesnapshot_id
    AND is2cc.cc_id IN (%s)
  LEFT JOIN IssueSnapshot2Label AS unfulfilled_restriction
    ON snap.id = unfulfilled_restriction.issuesnapshot_id
    AND unfulfilled_restriction.label_id IN (
      SELECT l.id FROM LabelDef l WHERE l.project_id = %s
      AND LOWER(l.label) LIKE 'restrict-view-%%'
    )
    AND unfulfilled_restriction.label_id NOT IN (%s)
  LEFT JOIN Issue i ON snap.issue_id = i.id
  WHERE snap.period_start <= %s
    AND snap.period_end > %s
    AND snap.project_id = %s
    AND snap.is_open = 1
    AND i.is_spam = 0
    AND (
      snap.reporter_id in (%s)
      OR snap.owner_id in (%s)
      OR is2cc.cc_id IS NOT NULL
      OR unfulfilled_restriction.label_id IS NULL
    )
  GROUP BY l.label
'''
