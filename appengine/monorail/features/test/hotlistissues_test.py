# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unit tests for issuelist module."""

import unittest

from features import hotlistissues
from framework import sorting
from services import service_manager
from testing import fake
from testing import testing_helpers


class HotlistIssuesUnitTest(unittest.TestCase):

  def setUp(self):
    self.services = service_manager.Services(
        issue=fake.IssueService(),
        project=fake.ProjectService(),
        features=fake.FeaturesService(),
        cache_manager=fake.CacheManager())
    self.servlet = hotlistissues.HotlistIssues(
        'req', 'res', services=self.services)
    self.servlet.services.project.TestAddProject('ProjectName', project_id=001)
    issue1 = fake.MakeTestIssue(
        001, 1, 'issue_summary', 'New', 111L, project_name='ProjectName')
    self.services.issue.TestAddIssue(issue1)
    issue2 = fake.MakeTestIssue(
        001, 2, 'issue_summary2', 'New', 111L, project_name='ProjectName')
    self.services.issue.TestAddIssue(issue2)
    issue3 = fake.MakeTestIssue(
        001, 3, 'issue_summary3', 'New', 222L, project_name='ProjectName')
    self.services.issue.TestAddIssue(issue3)
    issues = [issue1, issue2, issue3]
    iid_rank_pairs = [
        (issue.issue_id, rank) for rank, issue in enumerate(issues)]
    self.test_hotlist = self.services.features.TestAddHotlist(
        'hotlist', hotlist_id=123,
        iid_rank_pairs=iid_rank_pairs)
    self.hotlistissues = self.test_hotlist.iid_rank_pairs
    self.mr = testing_helpers.MakeMonorailRequest(hotlist = self.test_hotlist)
    self.mr.hotlist_id = self.test_hotlist.hotlist_id
    self.mr.auth.user_id = 111
    sorting.InitializeArtValues(self.services)

  def testAssertBasePermissions(self):
    # TODO(jojwang): Write this test
    pass

  def testGatherPageData(self):
    # TODO(jojwang): Write this test
    pass

  def testGetTableViewData(self):
    # TODO(jojwang): Write this test
    pass

  def testGetGridViewData(self):
    # TODO(jojwang): Write this test
    pass

  def testProcessFormData_NoNewIssues(self):
    post_data = fake.PostData(remove=['false'], add_local_ids=[''])
    url = self.servlet.ProcessFormData(self.mr, post_data)
    self.assertTrue(url.endswith('u/111/hotlists/123'))
    self.assertEqual(self.test_hotlist.iid_rank_pairs, self.hotlistissues)

  def testProcessFormData_NormalAddIssues(self):
    # TODO(jojwang): fake.FeaturesService needs an UpdateHotlistIssues
    pass


  def testProcessFormData_NormalRemoveIssues(self):
    # TODO(jojwang): write this test after updating fake
    pass

  def testProcessFormData_ChangeIssuesPP(self):
    # TODO(jojwang): write this test after updating fake
    pass
