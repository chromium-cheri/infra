# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
"""Tests for converting internal protorpc to external protoc."""

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

from mock import MagicMock, patch
from google.appengine.api import app_identity

from api.v1 import projects_helpers
from framework import gcs_helpers
from proto import project_pb2


class ProjectsHelpersTest(unittest.TestCase):

  def setUp(self):
    self.project_1 = project_pb2.MakeProject(
        'proj', project_id=123, logo_gcs_id='abc')

  @patch('google.appengine.api.app_identity.get_default_gcs_bucket_name')
  @patch('framework.gcs_helpers.SignUrl')
  def testComputeProjectThumbnailUrl(
      self, mock_SignUrl, mock_get_default_gcs_bucket_name):
    bucket_name = 'testbucket'
    expected_url = 'signed/url'

    mock_get_default_gcs_bucket_name.return_value = bucket_name
    mock_SignUrl.return_value = expected_url

    self.assertEqual(
        expected_url, projects_helpers.ComputeProjectThumbnailUrl(
            self.project_1))
    mock_get_default_gcs_bucket_name.assert_called_once()
    mock_SignUrl.assert_called_once_with(
        bucket_name, self.project_1.logo_gcs_id + '-thumbnail')
