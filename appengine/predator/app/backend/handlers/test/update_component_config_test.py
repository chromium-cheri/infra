# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import copy
import json
import mock
import re
import webapp2
import webtest

from google.appengine.api import users

from backend.handlers.update_component_config import (
    GetComponentClassifierConfig)
from backend.handlers.update_component_config import UpdateComponentConfig
from common.model.crash_config import CrashConfig
from frontend.handlers import crash_config
from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.testcase import TestCase
from libs.http.retry_http_client import RetryHttpClient


_MOCK_OWNERS_MAPPINGS = json.dumps({
  'component-to-team': {
      "compoA": "team1@chromium.org",
      "compoB": "team2@chromium.org",
      "compoD": "team4@chromium.org"
    },
  'dir-to-component': {
      "dirA": "compoA",
      "dirB": "compoB",
      "dirC": "compoB",
      "dirE": "compoE",
    }
})


_MOCK_CONFIG = {
    'component_info': [
        {'dirs': ['src/dirA'], 'component': 'compoA',
         'team': 'team1@chromium.org'},
        {'dirs': ['src/dirC', 'src/dirB'], 'component': 'compoB',
         'team': 'team2@chromium.org'},
        {'dirs': ['src/dirE'], 'component': 'compoE'},
    ],
    'top_n': 4,
}

_MOCK_CURRENT_CONFIG = {
    'component_info': [
        {'dirs': ['src/dirA'], 'component': 'compoA',
         'team': 'team1@chromium.org'},
    ],
    'top_n': 4,
}


class DummyHttpClient(HttpClientAppengine):
  def __init__(self):
    super(DummyHttpClient, self).__init__()
    self.requests = []
    self.request_count = 0

  def Get(self, url, params=None, timeout_seconds=60,  # pylint: disable=W
          max_retries=5, retry_backoff=1.5, headers=None):  # pylint: disable=W
    if url == 'mock_owners_mapping.json':
      return 200, _MOCK_OWNERS_MAPPINGS
    else:
      return 500, {}


class UpdateComponentConfigTest(TestCase):
  """Tests utility functions and ``CrashConfig`` handler."""
  app_module = webapp2.WSGIApplication([
      ('/process/update-component-config', UpdateComponentConfig),
  ], debug=True)

  def setUp(self):
    super(UpdateComponentConfigTest, self).setUp()
    self.http_client_for_git = self.GetMockHttpClient()

  def testGetComponentClassifierConfig(self):
    component_classifier_config = GetComponentClassifierConfig(
        _MOCK_CURRENT_CONFIG, 'mock_owners_mapping.json', DummyHttpClient())
    self.assertDictEqual(_MOCK_CONFIG, component_classifier_config)

  def testGetComponentClassifierConfigNoOWNERS(self):
    component_classifier_config = GetComponentClassifierConfig(
        _MOCK_CURRENT_CONFIG, 'mock_no_owner', DummyHttpClient())
    self.assertIsNone(component_classifier_config)

  @mock.patch(
      'backend.handlers.update_component_config.GetComponentClassifierConfig')
  def testHandleGet(self, mocked_get_component_classifier_config):
    mocked_get_component_classifier_config.return_value = _MOCK_CONFIG
    self.mock_current_user(user_email='test@chromium.org', is_admin=True)
    response = self.test_app.get('/process/update-component-config',
                                 headers={'X-AppEngine-Cron': 'true'})
    self.assertEqual(response.status_int, 200)
    self.assertDictEqual(_MOCK_CONFIG, CrashConfig.Get().component_classifier)
