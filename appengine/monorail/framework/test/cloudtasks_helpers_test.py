# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Tests for the cloud tasks helper module."""
import unittest
import mock

import settings

from framework import cloudtasks_helpers as ct_helpers


class CloudTasksHelpersTest(unittest.TestCase):

  @mock.patch('framework.cloudtasks_helpers._get_client')
  def test_create_task(self, get_client_mock):
    queue = 'somequeue'
    ct_helpers.create_task(queue, {'app_engine_http_request': {}})

    get_client_mock().queue_path.assert_called_with(
        settings.app_id, settings.CLOUD_TASKS_REGION, queue)
    get_client_mock().create_task.assert_called_once()
