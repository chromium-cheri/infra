# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import mock
import main

from google.appengine.datastore import datastore_stub_util
from google.appengine.ext import ndb

from common import request_entity
from findit import findit
from third_party.testing_utils import testing

class FindItAPITestCase(testing.AppengineTestCase):
  app_module = main.app

  # This is needed to be able to test handlers using cross-group transactions.
  datastore_stub_consistency_policy = (
      datastore_stub_util.PseudoRandomHRConsistencyPolicy(probability=1))

  def setUp(self):
    super(FindItAPITestCase, self).setUp()
    self.maxDiff = None
    self.client = mock.Mock()
    self.build_client = mock.Mock(return_value=self.client)
    self.patchers = [
        mock.patch(
            'endpoints_client.endpoints.build_client', self.build_client),
        mock.patch('endpoints_client.endpoints.retry_request', mock.Mock()),
    ]
    for patcher in self.patchers:
      patcher.start()

  def tearDown(self):
    for patcher in self.patchers:
      patcher.stop()
    super(FindItAPITestCase, self).tearDown()

  def test_creates_flake_request_correctly(self):
    api = findit.FindItAPI()
    request = request_entity(
        'test_master', 'test_builder', 1234, 'test_step', 'test')
    api.flakeSwarmingTaskRequest(request)
    self.client.flakeswarmingtask.assert_called_once_with(body={
      'master_name': 'test_master',
      'builder_name': 'test_builder',
      'build_number': 1234,
      'step_name': 'test_step',
      'test_name': 'test'
    })

  @mock.patch('google.appengine.api.app_identity.get_application_id',
              lambda: 'x-staging')
  def test_uses_staging_instance(self):
    findit.FindItAPI()
    self.assertEquals(self.build_client.call_count, 1)
    self.assertEquals(self.build_client.call_args[0][0], 'findit')
    self.assertEquals(self.build_client.call_args[0][1], 'v1')
    self.assertEquals(
        self.build_client.call_args[0][2], 'https://findit-for-me-staging.'
        'appspot.com/_ah/api/discovery/v1/apis/{api}/{apiVersion}/rest')

  def test_uses_prod_instance_by_default(self):
    findit.FindItAPI()
    self.assertEquals(self.build_client.call_count, 1)
    self.assertEquals(self.build_client.call_args[0][0], 'findit')
    self.assertEquals(self.build_client.call_args[0][1], 'v1')
    self.assertEquals(
        self.build_client.call_args[0][2], 'https://findit-for-me.appspot.com/'
        '_ah/api/discovery/v1/apis/{api}/{apiVersion}/rest')
