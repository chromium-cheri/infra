# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the issues servicer."""

import unittest

import mox

from api import issues_servicer
from api import monorail_v2_api_request
from api.api_proto import issues_pb2
from components.prpc import context
from components.prpc import server
from framework import authdata
from testing import fake
from services import service_manager


class IssuesServicerTest(unittest.TestCase):

  def setUp(self):
    self.mox = mox.Mox()
    self.cnxn = fake.MonorailConnection()
    self.services = service_manager.Services(
        config=fake.ConfigService(),
        issue=fake.IssueService(),
        user=fake.UserService(),
        project=fake.ProjectService(),
        features=fake.FeaturesService())
    self.project = self.services.project.TestAddProject(
        'proj', project_id=789, owner_ids=[111L])
    self.user = self.services.user.TestAddUser('owner@example.com', 111L)
    self.issue = fake.MakeTestIssue(789, 1, 'sum', 'New', 111L)
    self.services.issue.TestAddIssue(self.issue)
    self.issues_svcr = issues_servicer.IssuesServicer(self.services, None)
    self.context = context.ServicerContext()
    self.context.set_code(server.StatusCode.OK)

  def tearDown(self):
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def testCreateIssue(self):
    """API call to CreateIssue can reach Do* method."""
    request = issues_pb2.CreateIssueRequest(
        project_name='proj',
        issue=issues_pb2.Issue(
            project_name='proj', local_id=1, summary='sum'))
    # pylint: disable=unexpected-keyword-arg
    response = self.issues_svcr.CreateIssue(
        request, self.context,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    self.assertEqual(server.StatusCode.OK, self.context.code)
    self.assertEqual('proj', response.project_name)

  def testDoCreateIssue_Normal(self):
    """We can create an issue."""
    request = issues_pb2.CreateIssueRequest(
        project_name='proj',
        issue=issues_pb2.Issue(
            project_name='proj', local_id=1, summary='sum'))
    mr = monorail_v2_api_request.MonorailV2APIRequest(
        self.cnxn, request, self.services,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    response = self.issues_svcr.DoCreateIssue(mr, request)
    self.assertEqual('proj', response.project_name)

  def testDeleteIssueComment(self):
    """API call to DeleteIssueComment can reach Do* method."""
    request = issues_pb2.DeleteIssueCommentRequest(
        project_name='proj', local_id=1, comment_id=11, delete=True)
    # pylint: disable=unexpected-keyword-arg
    response = self.issues_svcr.DeleteIssueComment(
        request, self.context,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    self.assertEqual(server.StatusCode.OK, self.context.code)
    self.assertTrue(response.deleted)

  def testDoDeleteIssueComment_Normal(self):
    """We can delete a comment."""
    request = issues_pb2.DeleteIssueCommentRequest(
        project_name='proj', local_id=1, comment_id=11, delete=True)
    mr = monorail_v2_api_request.MonorailV2APIRequest(
        self.cnxn, request, self.services,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    response = self.issues_svcr.DoDeleteIssueComment(mr, request)
    self.assertTrue(response.deleted)
