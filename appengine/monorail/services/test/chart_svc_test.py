# -*- coding: utf-8 -*-
# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unit tests for chart_svc module."""

import datetime
import unittest

import mox

from google.appengine.ext import testbed

from services import chart_svc
from services import service_manager
from framework import permissions
from framework import sql
from testing import fake


def MakeChartService(my_mox):
  chart_service = chart_svc.ChartService()
  for table_var in [ 'labeldef_tbl' ]:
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

  def tearDown(self):
    self.testbed.deactivate()
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def testQueryIssueSnapshots_InvalidBucketBy(self):
    with self.assertRaises(ValueError):
      self.services.chart.queryIssueSnapshots(self.cnxn,
      unixtime=1514764800,
      bucketby='rutabaga',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET)

  def testQueryIssueSnapshots_Components(self):
    self._setUpGetUserRestrictedLabels()

    self.cnxn.Execute('''
      %s
      FROM IssueSnapshot snap
      LEFT JOIN IssueSnapshot2Component AS is2c ON snap.id = is2c.issuesnapshot_id
      %s
      LEFT JOIN IssueSnapshot2Cc AS is2cc ON snap.id = is2cc.issuesnapshot_id
        AND is2cc.cc_id IN (%s)
      LEFT JOIN IssueSnapshot2Label AS unfulfilled_restriction
        ON snap.id = unfulfilled_restriction.issuesnapshot_id
        AND unfulfilled_restriction.label_id IN (
          SELECT l.id FROM LabelDef l WHERE l.project_id = %s AND l.label LIKE 'Restrict-View-%%' -- TODO: make this lowercase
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
      %s
    ''', [
      'SELECT c.path, COUNT(c.id)',
      'LEFT JOIN ComponentDef c ON is2c.component_id = c.id',
      '10, 20',
      789,
      '',
      1514764800,
      1514764800,
      789,
      '10, 20',
      '10, 20',
      'GROUP BY c.path',
    ]).AndReturn(FakeCursor([
      ('Bar', 7),
      ('Foo>Bar', 13),
    ]))

    self.mox.ReplayAll()
    self.services.chart.queryIssueSnapshots(self.cnxn,
      unixtime=1514764800,
      bucketby='component',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET)
    self.mox.VerifyAll()
    # TODO(CL): Is there anything useful to assert?

  def testQueryIssueSnapshots_Labels(self):
    self._setUpGetUserRestrictedLabels()

    self.cnxn.Execute('''
      %s
      FROM IssueSnapshot snap
      LEFT JOIN IssueSnapshot2Component AS is2c ON snap.id = is2c.issuesnapshot_id
      %s
      LEFT JOIN IssueSnapshot2Cc AS is2cc ON snap.id = is2cc.issuesnapshot_id
        AND is2cc.cc_id IN (%s)
      LEFT JOIN IssueSnapshot2Label AS unfulfilled_restriction
        ON snap.id = unfulfilled_restriction.issuesnapshot_id
        AND unfulfilled_restriction.label_id IN (
          SELECT l.id FROM LabelDef l WHERE l.project_id = %s AND l.label LIKE 'Restrict-View-%%' -- TODO: make this lowercase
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
      %s
    ''', [
      'SELECT l.label, COUNT(l.id)',
      'LEFT JOIN LabelDef l ON is2l.label_id = l.id',
      '10, 20',
      789,
      '',
      1514764800,
      1514764800,
      789,
      '10, 20',
      '10, 20',
      'GROUP BY l.label',
    ]).AndReturn(FakeCursor([
      ('Bar', 7),
      ('Foo', 13),
    ]))

    self.mox.ReplayAll()
    self.services.chart.queryIssueSnapshots(self.cnxn,
      unixtime=1514764800,
      bucketby='label',
      effective_ids=[10L, 20L],
      project=fake.Project(project_id=789),
      perms=permissions.USER_PERMISSIONSET)
    self.mox.VerifyAll()
    # TODO(CL): Is there anything useful to assert?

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

  def testGetUserRestrictedLabels_NoPerms(self):
    self._setUpGetUserRestrictedLabels()

    self.mox.ReplayAll()
    all_restricted_label_ids, users_restricted_label_ids = \
      self.services.chart.getUserRestrictedLabels(self.cnxn,
        project=fake.Project(project_id=789),
        effective_ids=[10L, 20L],
        perms=permissions.USER_PERMISSIONSET)
    self.mox.VerifyAll()

    self.assertEqual(all_restricted_label_ids, set(['11', '12']))
    self.assertEqual(users_restricted_label_ids, set())

  def testGetUserRestrictedLabels_SomePerms(self):
    self._setUpGetUserRestrictedLabels()
    perms = permissions.PermissionSet(['BarPerm'])

    self.mox.ReplayAll()
    all_restricted_label_ids, users_restricted_label_ids = \
      self.services.chart.getUserRestrictedLabels(self.cnxn,
        project=fake.Project(project_id=789),
        effective_ids=[10L, 20L],
        perms=perms)
    self.mox.VerifyAll()

    self.assertEqual(all_restricted_label_ids, set(['11', '12']))
    self.assertEqual(users_restricted_label_ids, set(['12']))


# TODO(CL): Replace this with a stub object
class FakeCursor(object):
  def __init__(self, results):
    self.results = results
  def fetchall(self):
    return self.results
  def close(self):
    pass
