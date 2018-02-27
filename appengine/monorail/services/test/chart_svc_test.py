# -*- coding: utf-8 -*-
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unit tests for chart_svc module."""

import datetime
import mox
import re
import unittest

from google.appengine.ext import testbed

from services import chart_svc
from services import config_svc
from services import service_manager
from framework import permissions
from framework import sql
from testing import fake
from search import search_helpers


def MakeChartService(my_mox):
  chart_service = chart_svc.ChartService()
  for table_var in ['issuesnapshot_tbl', 'labeldef_tbl']:
    setattr(chart_service, table_var, my_mox.CreateMock(sql.SQLTableManager))
  return chart_service


class ChartServiceTest(unittest.TestCase):

  def setUp(self):
    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.testbed.init_memcache_stub()

    self.mox = mox.Mox()
    self.cnxn = self.mox.CreateMock(sql.MonorailConnection)
    self.services = service_manager.Services()
    self.services.chart = MakeChartService(self.mox)
    self.config_service = fake.ConfigService()

  def tearDown(self):
    self.testbed.deactivate()
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def _setUpGetUserRestrictedLabels(self):
    """Sets up mocks for calling getUserRestrictedLabels."""
    self.services.chart.labeldef_tbl.Select(self.cnxn,
      cols=['id', 'label'],
      where=[
        ('LOWER(label) LIKE %s', ['restrict-view-%']),
        ('project_id = %s', [789]),
      ]).AndReturn([
        (11, 'Restrict-View-FooPerm'),
        (12, 'Restrict-View-BarPerm'),
      ])

  def testQueryIssueSnapshots_InvalidBucketBy(self):
    """Make sure the `bucketby` argument is checked."""
    with self.assertRaises(ValueError):
      self.services.chart.QueryIssueSnapshots(
      self.cnxn,
      self.config_service,
      unixtime=1514764800,
      bucketby='rutabaga',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET,
      label_prefix='rutabaga')

  def testQueryIssueSnapshots_NoLabelPrefix(self):
    """Make sure the `label_prefix` argument is required."""
    with self.assertRaises(ValueError):
      self.services.chart.QueryIssueSnapshots(
      self.cnxn,
      self.config_service,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET)

  def testQueryIssueSnapshots_Components(self):
    """Test a burndown query from a regular user grouping by component."""
    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Comp.path', 'COUNT(DISTINCT(Comp.id))'],
      group_by=['Comp.path'],
      left_joins=[
          ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
          ('IssueSnapshot2Cc AS Is2cc'
           ' ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
           ' AND Is2cc.cc_id IN (%s,%s)', ['10', '20']),
          ('IssueSnapshot2Label AS Forbidden_label'
           ' ON IssueSnapshot.id = Forbidden_label.issuesnapshot_id'
           ' AND Forbidden_label.label_id IN ()', []),
          ('IssueSnapshot2Component AS Is2c'
           ' ON Is2c.issuesnapshot_id = IssueSnapshot.id', []),
          ('ComponentDef AS Comp ON Comp.id = Is2c.component_id', [])
        ],
        where=[
          ('IssueSnapshot.period_start <= %s', [1514764800]),
          ('IssueSnapshot.period_end > %s', [1514764800]),
          ('IssueSnapshot.project_id = %s', [789]),
          ('IssueSnapshot.is_open = %s', [1]),
          ('Issue.is_spam = %s', [0]),
          ('Issue.is_deleted = %s', [0]),
          ('(IssueSnapshot.reporter_id IN (%s,%s)'
           ' OR IssueSnapshot.owner_id IN (%s,%s)'
           ' OR Is2cc.cc_id IS NOT NULL'
           ' OR Forbidden_label.label_id IS NULL)',
           ['10', '20', '10', '20']
          )
        ]
    ).AndReturn([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ])

    self.mox.ReplayAll()
    self.services.chart.QueryIssueSnapshots(
      self.cnxn,
      self.config_service,
      unixtime=1514764800,
      bucketby='component',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms = permissions.PermissionSet(['BarPerm']))
    self.mox.VerifyAll()

  def testQueryIssueSnapshots_Labels(self):
    """Test a burndown query from a regular user grouping by label."""
    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Lab.label', 'COUNT(DISTINCT(Lab.id))'],
      group_by=['Lab.label'],
      left_joins=[
          ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
          ('IssueSnapshot2Cc AS Is2cc'
           ' ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
           ' AND Is2cc.cc_id IN (%s,%s)', ['10', '20']),
          ('IssueSnapshot2Label AS Forbidden_label'
           ' ON IssueSnapshot.id = Forbidden_label.issuesnapshot_id'
           ' AND Forbidden_label.label_id IN ()', []),
          ('IssueSnapshot2Label AS Is2l'
           ' ON Is2l.issuesnapshot_id = IssueSnapshot.id', []),
          ('LabelDef AS Lab ON Lab.id = Is2l.label_id', [])
        ],
        where=[
          ('IssueSnapshot.period_start <= %s', [1514764800]),
          ('IssueSnapshot.period_end > %s', [1514764800]),
          ('IssueSnapshot.project_id = %s', [789]),
          ('IssueSnapshot.is_open = %s', [1]),
          ('Issue.is_spam = %s', [0]),
          ('Issue.is_deleted = %s', [0]),
          ('(IssueSnapshot.reporter_id IN (%s,%s)'
           ' OR IssueSnapshot.owner_id IN (%s,%s)'
           ' OR Is2cc.cc_id IS NOT NULL'
           ' OR Forbidden_label.label_id IS NULL)',
           ['10', '20', '10', '20']
          ),
          ('Lab.label LIKE "%s%%"', ['Foo'])
        ]
    ).AndReturn([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ])

    self.mox.ReplayAll()
    self.services.chart.QueryIssueSnapshots(
      self.cnxn,
      self.config_service,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms = permissions.PermissionSet(['BarPerm']),
      label_prefix='Foo')
    self.mox.VerifyAll()

  def testQueryIssueSnapshots_LabelsNotLoggedInUser(self):
    """Tests fetching burndown snapshot counts grouped by labels
    for a user who is not logged in.
    """
    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Lab.label', 'COUNT(DISTINCT(Lab.id))'],
      group_by=['Lab.label'],
      left_joins=[
          ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
          ('IssueSnapshot2Cc AS Is2cc'
           ' ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
           ' AND Is2cc.cc_id IN ()', []),
          ('IssueSnapshot2Label AS Forbidden_label'
           ' ON IssueSnapshot.id = Forbidden_label.issuesnapshot_id'
           ' AND Forbidden_label.label_id IN ()', []),
          ('IssueSnapshot2Label AS Is2l'
           ' ON Is2l.issuesnapshot_id = IssueSnapshot.id', []),
          ('LabelDef AS Lab ON Lab.id = Is2l.label_id', [])
        ],
        where=[
          ('IssueSnapshot.period_start <= %s', [1514764800]),
          ('IssueSnapshot.period_end > %s', [1514764800]),
          ('IssueSnapshot.project_id = %s', [789]),
          ('IssueSnapshot.is_open = %s', [1]),
          ('Issue.is_spam = %s', [0]),
          ('Issue.is_deleted = %s', [0]),
          ('(IssueSnapshot.reporter_id IN ()'
           ' OR IssueSnapshot.owner_id IN ()'
           ' OR Is2cc.cc_id IS NOT NULL'
           ' OR Forbidden_label.label_id IS NULL)',
           []
          ),
          ('Lab.label LIKE "%s%%"', ['Foo'])
        ]
    ).AndReturn([
      ('Bar', 7),
      ('Foo', 13),
    ])

    self.mox.ReplayAll()

    self.services.chart.QueryIssueSnapshots(
      self.cnxn,
      self.config_service,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=set([]),
      project=fake.Project(project_id=789),
      perms=permissions.READ_ONLY_PERMISSIONSET,
      label_prefix='Foo')
    self.mox.VerifyAll()
