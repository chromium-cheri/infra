# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""A service for querying data for charts.

Functions for querying the IssueSnapshot table and associated join tables.
"""

from framework import sql


ISSUESNAPSHOT_TABLE_NAME = 'IssueSnapshot'
LABELDEF_TABLE_NAME = 'LabelDef'

LABELDEF_COLS = ['id', 'project_id', 'label', 'rank', 'docstring',
  'deprecated']


class ChartService(object):
  """Class for querying chart data."""

  def __init__(self):
    self.issuesnapshot_tbl = sql.SQLTableManager(ISSUESNAPSHOT_TABLE_NAME)
    self.labeldef_tbl = sql.SQLTableManager(LABELDEF_TABLE_NAME)

  def queryIssueSnapshots(self, cnxn, unixtime, bucketby, effective_ids,
    project, perms):
    """Queries historical issue counts grouped by Component.

    Args:
      cnxn: A MonorailConnection.
      unixtime: An integer representing the Unix time in seconds.
    """

    eff_ids_fmt_strs = ','.join(['%s'] * len(effective_ids))
    eff_ids_strs = [str(eid) for eid in effective_ids]

    left_joins = [
      ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
    ]

    if bucketby == 'component':
      cols = ['Comp.path', 'COUNT(Comp.id)']
      left_joins.extend([
        (('IssueSnapshot2Component AS Is2c ON'
          ' Is2c.issuesnapshot_id = IssueSnapshot.id'), []),
        ('ComponentDef AS Comp ON Comp.id = Is2c.component_id', []),
      ])
      group_by = ['Comp.path']
    elif bucketby == 'label':
      cols = ['Lab.label', 'COUNT(Lab.id)']
      left_joins.extend([
        (('IssueSnapshot2Label AS Is2l'
          ' ON Is2l.issuesnapshot_id = IssueSnapshot.id'), []),
        ('LabelDef AS Lab ON Lab.id = Is2l.label_id', []),
      ])
      group_by = ['Lab.label']
    else:
      raise ValueError('`bucketby` must be in (component, label)')

    all_restricted_label_ids, user_restricted_label_ids = \
      self.getUserRestrictedLabels(cnxn,
        project=project,
        effective_ids=effective_ids,
        perms=perms)

    # TODO(jeffcarp): Followup: add support for user's query params.
    # TODO(jeffcarp): Disable permissions checking for project owners.
    # TODO(jeffcarp): Handle case where there are issues with no labels.

    where = [
      ('IssueSnapshot.period_start <= %s', [unixtime]),
      ('IssueSnapshot.period_end > %s', [unixtime]),
      ('IssueSnapshot.project_id = %s', [project.project_id]),
      ('IssueSnapshot.is_open = %s', [1]),
      ('Issue.is_spam = %s', [0]),
    ]

    if effective_ids:
      left_joins.append(((
        'IssueSnapshot2Cc AS Is2cc ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
        ' AND Is2cc.cc_id IN (%s)'
        ) % eff_ids_fmt_strs, eff_ids_strs
      ))
      left_joins.append(
        (('IssueSnapshot2Label AS Unfulfilled_restriction'
          ' ON IssueSnapshot.id = Unfulfilled_restriction.issuesnapshot_id'
          ' AND Unfulfilled_restriction.label_id IN (%s)'
          ' AND Unfulfilled_restriction.label_id NOT IN (%s)' % (
            ','.join(['%s'] * len(all_restricted_label_ids)),
            ','.join(['%s'] * len(user_restricted_label_ids))
          )
         ),
          [str(x) for x in all_restricted_label_ids] +
          [str(x) for x in user_restricted_label_ids]
        )
      )
      where.append(((
        '(IssueSnapshot.reporter_id IN (%s) '
        'OR IssueSnapshot.owner_id IN (%s) '
        'OR Is2cc.cc_id IS NOT NULL '
        'OR Unfulfilled_restriction.label_id IS NULL)'
      ) % (
        eff_ids_fmt_strs, eff_ids_fmt_strs
      ), [
        eff_ids_strs, eff_ids_strs
      ]))
    else:
      left_joins.append(
        (
          (
            'IssueSnapshot2Label AS Unfulfilled_restriction'
            ' ON IssueSnapshot.id = Unfulfilled_restriction.issuesnapshot_id'
            ' AND Unfulfilled_restriction.label_id IN (%s)'
          ) % (
            ','.join(['%s'] * len(all_restricted_label_ids))
          ),
          [str(x) for x in all_restricted_label_ids]
        )
      )
      where.append(('Unfulfilled_restriction.label_id IS NULL', []))

    print 'LEFT JOINS', left_joins

    result = self.issuesnapshot_tbl.Select(
      cnxn,
      cols=cols,
      left_joins=left_joins,
      where=where,
      group_by=group_by)
    print '-'*100
    print 'RESULT:', result
    print '-'*100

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
      x[0] for x in project_restricted_labels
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
