# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
"""Tests for the users servicer."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

from api import resource_name_converters as rnc
from api.v1 import users_servicer
from api.v1 import converters
from api.v1.api_proto import users_pb2
from api.v1.api_proto import user_objects_pb2
from framework import exceptions
from framework import monorailcontext
from framework import permissions
from services import features_svc
from services import user_svc
from services import service_manager


class HotlistsServicerTest(unittest.TestCase):

  def setUp(self):
    self.cnxn = fake.MonorailConnection()
    self.services = service_manager.Services(user=fake.UserService())
    self.users_svcr = users_servicer.UsersServicer(
        self.services, make_rate_limiter=False)

  def testBatchGetUsers(self):
    request = users_pb2.BatchGetUsersRequest(names=[])
    mc = monorailcontext.MonorailContext(
        self.services, cnxn=self.cnxn, requester=self.user_1.email)
    mc.LookupLoggedInUserPerms(None)
    response = self.CallWrapped(self.users_svcr.BatchGetUsers, mc, request)
    expected_users = []
    self.assertEqual(
        response, users_pb2.BatchGetUsersResponse(users=expected_users))
