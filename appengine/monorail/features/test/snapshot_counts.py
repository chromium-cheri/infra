# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for snapshot counts query handler."""

import json
import mox
import os
import unittest
import webapp2

from features import snapshot_counts
from framework import urls
from proto import tracker_pb2
from services import service_manager
from services import chart_svc
from testing import fake
from testing import testing_helpers

from google.appengine.api import taskqueue
from google.appengine.ext import testbed

class SnapshotCountsTest(unittest.TestCase):

  def setUp(self):
    self.cnxn = 'fake cnxn'
    self.mr = testing_helpers.MakeMonorailRequest()

    self.mox = mox.Mox()
    # MockChartService = self.mox.CreateMock(chart_svc.ChartService)
    # self.mox.StubOutClassWithMocks(chart_svc, 'ChartService')

    self.services = service_manager.Services(
      issue=fake.IssueService(),
      project=fake.ProjectService(), # TODO(CL) needed?
      user=fake.UserService(),
      chart=chart_svc.ChartService())
    self.servlet = snapshot_counts.SnapshotCounts('req', 'res',
      services=self.services)
    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.res = webapp2.Response()

  def tearDown(self):
    self.testbed.deactivate()

  def testSnapshotCounts_Empty(self):
    """Tests the case where:
    - There are no snapshots
    - end_timestamp is not supplied
    """
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=1514764800'
      '&bucketby=label'
      '&label_prefix=Type') % urls.SNAPSHOT_COUNTS,
      project=fake.Project(project_name='proj'),
      method='GET')

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), mox.IgnoreArg(), mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), label_prefix=mox.IgnoreArg()).AndReturn([])

    self.mox.ReplayAll()
    response = self.servlet.HandleRequest(mr)
    self.mox.VerifyAll()
    self.assertEqual(response, {
      'columns': ['Date'],
      'daily_results': [[1514764800]],
    })

  def testSnapshotCounts_Label(self):
    """Tests the case where:
    - Bucketing by label
    - end_timestamp is not supplied
    """
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=1514764800'
      '&bucketby=label'
      '&label_prefix=Type') % urls.SNAPSHOT_COUNTS,
      project=fake.Project(project_name='proj'),
      method='GET')

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), mox.IgnoreArg(), mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), label_prefix=mox.IgnoreArg()).AndReturn([
      ('name1', 12),
      ('name2', 14),
    ])

    self.mox.ReplayAll()
    response = self.servlet.HandleRequest(mr)
    self.mox.VerifyAll()
    self.assertEqual(response, {
      'columns': ['Date', 'name1', 'name2'],
      'daily_results': [[1514764800, 12, 14]],
    })
