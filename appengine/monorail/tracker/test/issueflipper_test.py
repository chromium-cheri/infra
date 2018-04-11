# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unittests for monorail.tracker.issueflipper."""

import mox
import unittest

import settings
from services import service_manager
from testing import fake
from testing import testing_helpers
from tracker import issueflipper


class IssueFlipperRedirectTest(unittest.TestCase):

  def setUp(self):
    '''
    self.project_name = 'proj'
    self.project_id = 987
    self.cnxn = 'fake cnxn'
    self.services = service_manager.Services(
        config=fake.ConfigService(),
        issue=fake.IssueService(),
        issue_star=fake.IssueStarService(),
        project=fake.ProjectService(),
        user=fake.UserService())
    self.project = self.services.project.TestAddProject(
      'proj', project_id=987, committer_ids=[111L])
    self.servlet = issueflipper.FlipperIndex(
        'req', 'res', services=self.services)
    self.services.user.TestAddUser('owner@example.com', 111L)
    self.issue = fake.MakeTestIssue(
        self.project.project_id, 1, 'sum', 'New', 111L, project_name='proj')
    '''
    self.mox = mox.Mox()

  def tearDown(self):
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def testGetAdjacentIssue(self):
    mr = testing_helpers.MakeMonorailRequest()
    test_issue = fake.MakeTestIssue(987, 123, 'summary', 'New', 111L,
                                    issue_id=567)

    class FakeWorkEnv():
      services = service_manager.Services(
          config=fake.ConfigService(),
          issue=fake.IssueService(),
          project=fake.ProjectService(),
          user=fake.UserService())
      def FindIssuePositionInSearch(self, issue):
        return None, None, 567, None

    we = FakeWorkEnv()
    we.services.issue.TestAddIssue(test_issue)

    adj_issue = issueflipper.GetAdjacentIssue(mr, we, test_issue, hotlist=None, next_issue=True)
    print adj_issue
    self.assertEqual(adj_issue, test_issue)

# def testFlipperNext():
#  mr = testing_helpers.MakeMonorailRequest(project=self.project)

'''
mr = testing_helpers.MakeMonorailRequest(project=self.project)
    mr.query = query
    mr.sort_spec = sort_spec
    mr.can = can
    mr.project_name = self.project.project_name
    mr.project = self.project

    for idx in range(create_issues):
      _local_id = services.issue.CreateIssue(
          self.cnxn, services, self.project.project_id,
          'summary_%d' % idx, 'status', 111L, [], [], [], [], 111L,
          'description_%d' % idx)

    self.assertEqual(
        expected,
        issueflipper._ShouldShowFlipper(mr, services))

  def testShouldShowFlipper_RegularSizedProject(self):
    # If the user is looking for a specific issue, no flipper.
    self.VerifyShouldShowFlipper(
        False, '123', '', tracker_constants.OPEN_ISSUES_CAN)
    self.VerifyShouldShowFlipper(False, '123', '', 5)
    self.VerifyShouldShowFlipper(
        False, '123', 'priority', tracker_constants.OPEN_ISSUES_CAN)

    # If the user did a search or sort or all in a small can, show flipper.
    self.VerifyShouldShowFlipper(
        True, 'memory leak', '', tracker_constants.OPEN_ISSUES_CAN)
    self.VerifyShouldShowFlipper(
        True, 'id=1,2,3', '', tracker_constants.OPEN_ISSUES_CAN)
    # Any can other than 1 or 2 is doing a query and so it should have a
    # failry narrow result set size.  5 is issues starred by me.
    self.VerifyShouldShowFlipper(True, '', '', 5)
    self.VerifyShouldShowFlipper(
        True, '', 'status', tracker_constants.OPEN_ISSUES_CAN)

    # In a project without a huge number of issues, still show the flipper even
    # if there was no specific query.
    self.VerifyShouldShowFlipper(
        True, '', '', tracker_constants.OPEN_ISSUES_CAN)

  def testShouldShowFlipper_LargeSizedProject(self):
    settings.threshold_to_suppress_prev_next = 1

    # In a project that has tons of issues, save time by not showing the
    # flipper unless there was a specific query, sort, or can.
    self.VerifyShouldShowFlipper(
        False, '', '', tracker_constants.ALL_ISSUES_CAN, create_issues=3)
    self.VerifyShouldShowFlipper(
        False, '', '', tracker_constants.OPEN_ISSUES_CAN, create_issues=3)

class FlipperTest(unittest.TestCase):

  def setUp(self):
    self.services = service_manager.Services(
        config=fake.ConfigService(),
        issue=fake.IssueService(),
        user=fake.UserService(),
        project=fake.ProjectService(),
        cache_manager=fake.CacheManager())
    self.mr = testing_helpers.MakeMonorailRequest()
    sorting.InitializeArtValues(self.services)

    self.services.project.TestAddProject('proj1', project_id=1)
    self.services.project.TestAddProject('proj2', project_id=2)
    self.issue1 = fake.MakeTestIssue(
        001, 1, 'issue_summary', 'New', 111L, project_name='project1',
        issue_id=1L)
    self.services.issue.TestAddIssue(self.issue1)
    self.issue2 = fake.MakeTestIssue(
         001, 2, 'issue_summary', 'New', 111L, project_name='project1',
         issue_id=2L)
    self.services.issue.TestAddIssue(self.issue2)
    self.issue3 = fake.MakeTestIssue(
         002, 3, 'issue_summary', 'New', 111L, project_name='project2',
         issue_id=3L)
    self.services.issue.TestAddIssue(self.issue3)
    ts = 1508139356
    self.hotlist_item_fields = [(1L, 10, 111L, ts, ''), (2L, 20, 111L, ts, ''),
                                (3L, 30, 111L, ts, '')]
    self.hotlist = fake.Hotlist('name', 123, self.hotlist_item_fields)

  def testAssignFlipperValues_Normal(self):
    hotlist_flipper = issuedetail._HotlistFlipper(
        self.mr, self.services, self.issue2, self.hotlist)
    hotlist_flipper.AssignFlipperValues(self.mr, 1L, 1, 3L, 3)
    self.assertTrue(hotlist_flipper.show)
    self.assertEqual(hotlist_flipper.current, 2)
    self.assertEqual(hotlist_flipper.total_count, 3)
    self.assertEqual(hotlist_flipper.next_id, 3L)
    self.assertEqual(hotlist_flipper.next_project_name, 'project2')
    self.assertTrue('/project2/' in hotlist_flipper.next_url)
    self.assertTrue('/project1/' in hotlist_flipper.prev_url)

  def testAssignFlipperValues_First(self):
    hotlist_flipper = issuedetail._HotlistFlipper(
        self.mr, self.services, self.issue1, self.hotlist)
    hotlist_flipper.AssignFlipperValues(self.mr, None, 0, 2L, 3)
    self.assertTrue(hotlist_flipper.show)
    self.assertEqual(hotlist_flipper.current, 1)
    self.assertEqual(hotlist_flipper.total_count, 3)
    self.assertEqual(hotlist_flipper.next_id, 2L)
    self.assertEqual(hotlist_flipper.next_project_name, 'project1')
    self.assertTrue('/project1/' in hotlist_flipper.next_url)
    self.assertEqual(hotlist_flipper.prev_url, '')

  def testAssignFlipperValues_Last(self):
    hotlist_flipper = issuedetail._HotlistFlipper(
        self.mr, self.services, self.issue3, self.hotlist)
    hotlist_flipper.AssignFlipperValues(self.mr, 2L, 2, None, 3)
    self.assertTrue(hotlist_flipper.show)
    self.assertEqual(hotlist_flipper.current, 3)
    self.assertEqual(hotlist_flipper.total_count, 3)
    self.assertEqual(hotlist_flipper.next_id, None)
    self.assertEqual(hotlist_flipper.next_project_name, None)
    self.assertTrue('/project1/' in hotlist_flipper.prev_url)
    self.assertEqual(hotlist_flipper.next_url, '')

  def testAssignFlipperValues_NoShow(self):
    one_issue_hotlist = fake.Hotlist(
        'name1', 122, [self.hotlist_item_fields[0]])
    no_show_hotlist_flipper = issuedetail._HotlistFlipper(
        self.mr, self.services, self.issue1, one_issue_hotlist)
    no_show_hotlist_flipper.AssignFlipperValues(self.mr, None, 0, None, 1)
    self.assertFalse(no_show_hotlist_flipper.show)

  # TODO(jojwang): Test other flipper functions
'''
