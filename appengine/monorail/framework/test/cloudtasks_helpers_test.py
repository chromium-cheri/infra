# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Tests for the cloud tasks helper module."""

import unittest

from framework import cloudtasks_helpers as ct_helpers


class CloudTasksHelpersTest(unittest.TestCase):

  def testGetClient(self):
    client = ct_helpers.GetClient()
    self.assertIsInstance(client, ct_helpers.CloudTasksClientWrapper)

  def testWrappedCreateTask(self):
    # TODO: mock and assert actual cloud-tasks.create_task gets called
    pass

  def testWrappedCreateTask_OnFailure(self):
    # TODO: assert in case of create_task failure, we catch gracefully
    pass

  def testWrappedGetParent(self):
    # TODO mock and assert actual cloud-tasks.queue_path gets called
    pass
