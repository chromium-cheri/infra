# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is govered by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the UserCommits module."""

import unittest

import mock
import mox

from mock import Mock

from sitewide import usercommits
from framework import sql
from services import service_manager
from testing import fake
from testing import testing_helpers


class UserCommitsTest(unittest.TestCase):

  def setUp(self):
    self.cnxn = 'fake cnxn'
    self.services = service_manager.Services(
      user=fake.UserService()
    )
