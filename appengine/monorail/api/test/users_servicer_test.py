# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the users servicer."""

import unittest

import mox
from components.prpc import codes
from components.prpc import context
from components.prpc import server

from api import users_servicer
from api.api_proto import users_pb2
from framework import authdata
from framework import monorailcontext
from framework import framework_helpers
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
        usergroup=fake.UserGroupService(),
        project=fake.ProjectService(),
        features=fake.FeaturesService())
    self.project = self.services.project.TestAddProject('proj', project_id=987)
    self.user = self.services.user.TestAddUser('owner@example.com', 111L)
    self.users_svcr = users_servicer.UsersServicer(
        self.services, make_rate_limiter=False)
    self.prpc_context = context.ServicerContext()
    self.prpc_context.set_code(codes.StatusCode.OK)

  def tearDown(self):
    self.mox.UnsetStubs()
    self.mox.ResetAll()

  def testGetUserByEmail(self):
    """API call to GetUserRequest can reach the Do* method."""
    self.assertIsNone(self.users_svcr.rate_limiter)
    request = users_pb2.GetUserByEmailRequest(email='test@example.com')
    response = self.users_svcr.GetUserByEmail(
        request, self.prpc_context, cnxn=self.cnxn,
        auth=authdata.AuthData(user_id=111L, email='owner@example.com'))
    self.assertEqual(codes.StatusCode.OK, self.prpc_context._code)
    hashed_email = framework_helpers.MurmurHash3_x86_32('test@example.com')
    self.assertEqual(hashed_email, response.user_id)

  def testDoGetUserByEmail_Normal(self):
    """We can get a user by email address."""
    request = users_pb2.GetUserByEmailRequest(email='test@example.com')
    mc = monorailcontext.MonorailContext(
        self.services, cnxn=self.cnxn, requester='owner@example.com')
    response = self.users_svcr.DoGetUserByEmail(mc, request)
    hashed_email = framework_helpers.MurmurHash3_x86_32('test@example.com')
    self.assertEqual(hashed_email, response.user_id)
