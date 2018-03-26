# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the users servicer."""

import unittest

import mox

from api import users_servicer
from api import monorail_v2_api_request
from api.api_proto import users_pb2
from components.prpc import context
from components.prpc import server
from framework import authdata
from testing import fake
from services import service_manager


class UsersServicerTest(unittest.TestCase):

  def setUp(self):
    self.mox = mox.Mox()
    self.cnxn = fake.MonorailConnection()
    self.services = service_manager.Services(
        config=fake.ConfigService(),
        issue=fake.IssueService(),
        user=fake.UserService(),
        project=fake.ProjectService(),
        features=fake.FeaturesService())
    self.project = self.services.project.TestAddProject('proj', project_id=987)
    self.user = self.services.user.TestAddUser('owner@example.com', 111L)
    self.users_svcr = users_servicer.UsersServicer(self.services, None)
    self.context = context.ServicerContext()
    self.context.set_code(server.StatusCode.OK)

  def tearDown(self):
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def testGetUsers(self):
    """API call to GetUsers can reach the Do* method."""
    request = users_pb2.GetUserRequest(email='test@example.com')
    # pylint: disable=unexpected-keyword-arg
    response = self.users_svcr.GetUser(
        request, self.context,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    self.assertEqual(server.StatusCode.OK, self.context.code)
    self.assertEqual(hash('test@example.com'), response.id)

  def testDoGetUsers_Normal(self):
    """We can get a user by email address."""
    request = users_pb2.GetUserRequest(email='test@example.com')
    mr = monorail_v2_api_request.MonorailV2APIRequest(
        self.cnxn, request, self.services,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    response = self.users_svcr.DoGetUser(mr, request)
    self.assertEqual(hash('test@example.com'), response.id)
