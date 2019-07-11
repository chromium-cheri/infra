# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Unit tests for deleteusers classes."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import mock
import unittest

from framework import deleteusers
from services import service_manager
from testing import fake
from testing import testing_helpers

class SendWipeoutUserListsTaskTest(unittest.TestCase):

  def setUp(self):
    self.services = service_manager.Services(user=fake.UserService())
    self.task = deleteusers.SendWipeoutUserListsTask(
        request=None, response=None, services=self.services)
    self.task.sendUserLists = mock.Mock()
    deleteusers.authorize = mock.Mock(return_value='service')
    self.user_1 = self.services.user.TestAddUser('user1@example.com', 111)
    self.user_2 = self.services.user.TestAddUser('user2@example.com', 222)
    self.user_3 = self.services.user.TestAddUser('user3@example.com', 333)

  def testHandleRequest(self):
    mr = testing_helpers.MakeMonorailRequest(path='url/url?batchsize=2')
    self.task.HandleRequest(mr)
    deleteusers.authorize.assert_called_once_with()
    expected_calls = [
        mock.call(
            'service', [{'id': self.user_1.email}, {'id': self.user_2.email}]),
        mock.call(
            'service', [{'id': self.user_3.email}])
    ]
    self.task.sendUserLists.assert_has_calls(expected_calls, any_order=True)

  def testHandleRequest_NoBatchSizeParam(self):
    mr = testing_helpers.MakeMonorailRequest()
    self.task.HandleRequest(mr)
    deleteusers.authorize.assert_called_once_with()
    self.task.sendUserLists.assert_called_once_with(
        'service', [
            {'id': self.user_1.email},
            {'id': self.user_2.email},
            {'id': self.user_3.email}])

  def testHandleRequest_NoUsers(self):
    mr = testing_helpers.MakeMonorailRequest()
    self.services.user.users_by_id = {}
    self.task.HandleRequest(mr)
    deleteusers.authorize.assert_not_called()
    self.task.sendUserLists.assert_not_called()
