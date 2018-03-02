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

    self.services = service_manager.Services(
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
    timestamp = 1514764800
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=%d'
      '&bucketby=label'
      '&label_prefix=Type') % (urls.SNAPSHOT_COUNTS, timestamp),
      project=fake.Project(project_name='proj'),
      method='GET')

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
      timestamp, 'label', mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), label_prefix='Type').AndReturn([])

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
    timestamp = 1514764800
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=%d'
      '&bucketby=label'
      '&label_prefix=Type') % (urls.SNAPSHOT_COUNTS, timestamp),
      project=fake.Project(project_name='proj'),
      method='GET')

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
      timestamp, 'label', mox.IgnoreArg(), mox.IgnoreArg(),
      mox.IgnoreArg(), label_prefix='Type').AndReturn([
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

  def testSnapshotCounts_LabelManyDays(self):
    """Tests the case where:
    - Bucketing by label
    - end_timestamp is supplied
    """
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=1514764800'
      '&end_timestamp=1515110400'
      '&bucketby=label'
      '&label_prefix=Type') % urls.SNAPSHOT_COUNTS,
      project=fake.Project(project_name='proj'),
      method='GET')

    expected_timestamps = [1514764800, 1514851200, 1514937600, 1515024000]

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    for index, timestamp in enumerate(expected_timestamps):
      self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
        timestamp, 'label', mox.IgnoreArg(), mox.IgnoreArg(),
        mox.IgnoreArg(), label_prefix=mox.IgnoreArg()).AndReturn([
        ('name1', index + 10),
        ('name2', index + 12),
      ])

    expected_daily_results = [
      [1514764800, 10, 12],
      [1514851200, 11, 13],
      [1514937600, 12, 14],
      [1515024000, 13, 15],
    ]

    self.mox.ReplayAll()
    response = self.servlet.HandleRequest(mr)
    self.mox.VerifyAll()
    self.assertEqual(response, {
      'columns': ['Date', 'name1', 'name2'],
      'daily_results': expected_daily_results,
    })

  def testSnapshotCounts_ComponentManyDays(self):
    """Tests the case where:
    - Bucketing by component
    - end_timestamp is supplied
    """
    mr = testing_helpers.MakeMonorailRequest(path=(
      '/p/proj%s?start_timestamp=1514764800'
      '&end_timestamp=1515110400'
      '&bucketby=component') % urls.SNAPSHOT_COUNTS,
      project=fake.Project(project_name='proj'),
      method='GET')

    expected_timestamps = [1514764800, 1514851200, 1514937600, 1515024000]

    self.mox.StubOutWithMock(self.services.chart, 'QueryIssueSnapshots')

    for index, timestamp in enumerate(expected_timestamps):
      self.services.chart.QueryIssueSnapshots(mox.IgnoreArg(), mox.IgnoreArg(),
        timestamp, 'component', mox.IgnoreArg(), mox.IgnoreArg(),
        mox.IgnoreArg(), label_prefix=mox.IgnoreArg()).AndReturn([
        ('name1', index + 10),
        ('name2', index + 12),
      ])

    expected_daily_results = [
      [1514764800, 10, 12],
      [1514851200, 11, 13],
      [1514937600, 12, 14],
      [1515024000, 13, 15],
    ]

    self.mox.ReplayAll()
    response = self.servlet.HandleRequest(mr)
    self.mox.VerifyAll()
    self.assertEqual(response, {
      'columns': ['Date', 'name1', 'name2'],
      'daily_results': expected_daily_results,
    })
