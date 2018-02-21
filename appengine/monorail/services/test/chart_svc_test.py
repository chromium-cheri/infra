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


def MakeChartService(my_mox):
  chart_service = chart_svc.ChartService()
  for table_var in ['issuesnapshot_tbl', 'labeldef_tbl']:
    setattr(chart_service, table_var, my_mox.CreateMock(sql.SQLTableManager))
  return chart_service


def MakeConfigService(cache_manager, my_mox):
  config_service = config_svc.ConfigService(cache_manager)
  for table_var in [
      'template_tbl', 'template2label_tbl', 'template2admin_tbl',
      'template2component_tbl', 'template2fieldvalue_tbl',
      'projectissueconfig_tbl', 'statusdef_tbl', 'labeldef_tbl', 'fielddef_tbl',
      'fielddef2admin_tbl', 'componentdef_tbl', 'component2admin_tbl',
      'component2cc_tbl', 'component2label_tbl', 'approvaldef2approver_tbl']:
    setattr(config_service, table_var, my_mox.CreateMock(sql.SQLTableManager))

  return config_service


class ChartServiceTest(unittest.TestCase):

  def setUp(self):
    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.testbed.init_memcache_stub()

    self.mox = mox.Mox()
    self.cnxn = self.mox.CreateMock(sql.MonorailConnection)
    self.services = service_manager.Services()
    self.services.chart = MakeChartService(self.mox)
    self.cache_manager = fake.CacheManager()
    self.services.config_service = MakeConfigService(self.cache_manager, self.mox)

  def tearDown(self):
    self.testbed.deactivate()
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def _setUpGetPersonalAtRiskLabelIDs(self):
    """Sets up mocks for calling search_helpers.GetPersonalAtRiskLabelIDs."""
    self.services.config_service.labeldef_tbl.Select(self.cnxn,
      cols=['id', 'project_id', 'rank', 'label', 'docstring', 'deprecated'],
      order_by=[('rank DESC', []), ('label DESC', [])],
      where=[('LOWER(label) LIKE %s', ['restrict-view-%'])]
    ).AndReturn([
      (123, None, None, 'label-1', None, None),
      (456, None, None, 'label-2', None, None),
    ])

  def testQueryIssueSnapshots_InvalidBucketBy(self):
    """Make sure the `bucketby` argument is checked."""
    with self.assertRaises(ValueError):
      self.services.chart.QueryIssueSnapshots(
      self.services.config_service,
      self.cnxn,
      unixtime=1514764800,
      bucketby='rutabaga',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET)

  def testQueryIssueSnapshots_Components(self):
    """Test a burndown query from a regular user grouping by component."""
    self._setUpGetPersonalAtRiskLabelIDs()

    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Comp.path', 'COUNT(Comp.id)'],
      group_by=['Comp.path'],
      left_joins=[
        ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
        ('IssueSnapshot2Component AS Is2c'
         ' ON Is2c.issuesnapshot_id = IssueSnapshot.id', []),
        ('ComponentDef AS Comp ON Comp.id = Is2c.component_id', []),
        ('IssueSnapshot2Cc AS Is2cc'
         ' ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
         ' AND Is2cc.cc_id IN (%s,%s)', ['10', '20']),
        ('IssueSnapshot2Label AS Unfulfilled_restriction'
         ' ON IssueSnapshot.id = Unfulfilled_restriction.issuesnapshot_id'
         ' AND Unfulfilled_restriction.label_id IN (%s,%s)'
         ' AND Unfulfilled_restriction.label_id NOT IN (%s)',
         ['11', '12', '12'])],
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
         ' OR Unfulfilled_restriction.label_id IS NULL)',
         ['10', '20', '10', '20'])]
    ).AndReturn([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ])

    self.mox.ReplayAll()
    self.services.chart.QueryIssueSnapshots(
      self.services.config_service,
      self.cnxn,
      unixtime=1514764800,
      bucketby='component',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms = permissions.PermissionSet(['BarPerm']))
    self.mox.VerifyAll()

  def testQueryIssueSnapshots_Labels(self):
    """Test a burndown query from a regular user grouping by label."""
    self._setUpGetPersonalAtRiskLabelIDs()

    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Lab.label', 'COUNT(Lab.id)'],
      group_by=['Lab.label'],
      left_joins=[
        ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
        ('IssueSnapshot2Label AS Is2l'
         ' ON Is2l.issuesnapshot_id = IssueSnapshot.id', []),
        ('LabelDef AS Lab ON Lab.id = Is2l.label_id', []),
        ('IssueSnapshot2Cc AS Is2cc'
         ' ON IssueSnapshot.id = Is2cc.issuesnapshot_id'
         ' AND Is2cc.cc_id IN (%s,%s)', ['10', '20']),
        ('IssueSnapshot2Label AS Unfulfilled_restriction'
         ' ON IssueSnapshot.id = Unfulfilled_restriction.issuesnapshot_id'
         ' AND Unfulfilled_restriction.label_id IN (%s,%s)'
         ' AND Unfulfilled_restriction.label_id NOT IN (%s)',
         ['11', '12', '12'])],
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
         ' OR Unfulfilled_restriction.label_id IS NULL)',
         ['10', '20', '10', '20'])
      ]
    ).AndReturn([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ])

    self.mox.ReplayAll()
    self.services.chart.QueryIssueSnapshots(
      self.services.config_service,
      self.cnxn,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms = permissions.PermissionSet(['BarPerm']))
    self.mox.VerifyAll()

  def testQueryIssueSnapshots_LabelsNotLoggedInUser(self):
    """Tests fetching burndown snapshot counts grouped by labels
    for a user who is not logged in.
    """
    self._setUpGetPersonalAtRiskLabelIDs()

    self.services.chart.issuesnapshot_tbl.Select(self.cnxn,
      cols=['Lab.label', 'COUNT(Lab.id)'],
      group_by=['Lab.label'],
      left_joins=[
        ('Issue ON IssueSnapshot.issue_id = Issue.id', []),
        ('IssueSnapshot2Label AS Is2l'
         ' ON Is2l.issuesnapshot_id = IssueSnapshot.id', []),
        ('LabelDef AS Lab ON Lab.id = Is2l.label_id', []),
        ('IssueSnapshot2Label AS Unfulfilled_restriction'
         ' ON IssueSnapshot.id = Unfulfilled_restriction.issuesnapshot_id'
         ' AND Unfulfilled_restriction.label_id IN (%s,%s)',
         ['11', '12']),
      ],
      where=[
        ('IssueSnapshot.period_start <= %s', [1514764800]),
        ('IssueSnapshot.period_end > %s', [1514764800]),
        ('IssueSnapshot.project_id = %s', [789]),
        ('IssueSnapshot.is_open = %s', [1]),
        ('Issue.is_spam = %s', [0]),
        ('Issue.is_deleted = %s', [0]),
        ('Unfulfilled_restriction.label_id IS NULL', [])]
    ).AndReturn([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ])

    self.mox.ReplayAll()
    self.services.chart.QueryIssueSnapshots(
      self.services.config_service,
      self.cnxn,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=set([]),
      project=fake.Project(project_id=789),
      perms = permissions.READ_ONLY_PERMISSIONSET)
    self.mox.VerifyAll()
  '''
  def testGetUserRestrictedLabels_NoPerms(self):
    """Test getting restricted labels for a user with no permissions."""
    self._setUpGetPersonalAtRiskLabelIDs()

    self.mox.ReplayAll()
    all_restricted_label_ids, users_restricted_label_ids = \
      self.services.chart.GetUserRestrictedLabels(self.cnxn,
        project=fake.Project(project_id=789),
        effective_ids=[10L, 20L],
        perms=permissions.USER_PERMISSIONSET)
    self.mox.VerifyAll()

    self.assertEqual(all_restricted_label_ids, set([11, 12]))
    self.assertEqual(users_restricted_label_ids, set())

  def testGetUserRestrictedLabels_SomePerms(self):
    """Test getting restricted labels for a user some permissions."""
    self._setUpGetPersonalAtRiskLabelIDs()
    perms = permissions.PermissionSet(['BarPerm'])

    self.mox.ReplayAll()
    all_restricted_label_ids, users_restricted_label_ids = \
      self.services.chart.GetUserRestrictedLabels(self.cnxn,
        project=fake.Project(project_id=789),
        effective_ids=[10L, 20L],
        perms=perms)
    self.mox.VerifyAll()

    self.assertEqual(all_restricted_label_ids, set([11, 12]))
    self.assertEqual(users_restricted_label_ids, set(['12']))
  '''
