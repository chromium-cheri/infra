# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock

from infra_api_clients import swarming_util
from infra_api_clients import swarming_isolate_util
from waterfall import waterfall_config
from waterfall.swarming_task_request import SwarmingTaskRequest
from waterfall.test import wf_testcase


class SwarmingTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(swarming_isolate_util, 'SendRequestToServerWithRetry')
  def testGetSwarmingTaskRequest(self, mock_get):
    task_request_json = {
        'expiration_secs': 2,
        'name': 'name',
        'parent_task_id': 'pti',
        'priority': 1,
        'properties': {
            'command': 'cmd',
            'dimensions': [{
                'key': 'd',
                'value': 'dv'
            }],
            'env': [{
                'key': 'e',
                'value': 'ev'
            }],
            'execution_timeout_secs': 4,
            'extra_args': ['--flag'],
            'grace_period_secs': 5,
            'idempotent': True,
            'inputs_ref': {
                'isolated': 'i',
                'isolatedserver': 'is',
                'namespace': 'ns',
            },
            'io_timeout_secs': 3,
        },
        'tags': ['tag'],
        'user': 'user',
        'pubsub_topic': None,
        'pubsub_auth_token': None,
        'pubsub_userdata': None,
    }
    task_id = '1'
    mock_get.return_value = (json.dumps(task_request_json), None)

    task_request = swarming_util.GetSwarmingTaskRequest(task_id, None)

    self.assertEqual(task_request_json, task_request.Serialize())

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=(None, {
          'code': 1,
          'message': 'error'
      }))
  def testGetSwarmingTaskRequestError(self, _):
    self.assertIsNone(swarming_util.GetSwarmingTaskRequest('task_id1', None))

  @mock.patch.object(swarming_isolate_util, 'SendRequestToServerWithRetry')
  def testTriggerSwarmingTask(self, mock_post):
    request = SwarmingTaskRequest()

    mock_post.return_value = json.dumps({'task_id': '1'}), None

    task_id, error = swarming_util.TriggerSwarmingTask(request, None)
    self.assertEqual('1', task_id)
    self.assertIsNone(error)

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=(None, {
          'code': 1,
          'message': 'error'
      }))
  def testTriggerSwarmingTaskError(self, _):
    request = SwarmingTaskRequest()
    task_id, error = swarming_util.TriggerSwarmingTask(request, None)
    self.assertIsNone(task_id)
    self.assertIsNotNone(error)

  @mock.patch.object(swarming_isolate_util, 'SendRequestToServerWithRetry')
  def testGetSwarmingTaskResultById(self, mock_get):
    task_id = '2944afa502297110'

    expected_outputs_ref = {
        'isolatedserver':
            waterfall_config.GetSwarmingSettings().get('isolated_server'),
        'namespace':
            'default-gzip',
        'isolated':
            'shard1_isolated'
    }

    response_json = {
        'task_id': '1',
        'state': 'COMPLETED',
        'outputs_ref': expected_outputs_ref
    }
    mock_get.return_value = json.dumps(response_json), None

    data, error = swarming_util.GetSwarmingTaskResultById(task_id, None)

    self.assertEqual('COMPLETED', data['state'])
    self.assertEqual(expected_outputs_ref, data['outputs_ref'])
    self.assertIsNone(error)

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=(None, {
          'code': 1,
          'message': 'error'
      }))
  def testGetSwarmingTaskResultByIdError(self, _):
    data, error = swarming_util.GetSwarmingTaskResultById('task_id', None)
    self.assertEqual({}, data)
    self.assertIsNotNone(error)

  @mock.patch.object(swarming_isolate_util, 'SendRequestToServerWithRetry')
  def testGetBotCounts(self, mock_fn):

    dimensions_str = '?dimensions=os:OS&dimensions=cpu:cpu'

    content_data = {'count': '10', 'dead': '1', 'quarantined': '0', 'busy': '5'}
    mock_fn.return_value = (json.dumps(content_data), None)

    self.assertEqual(content_data,
                     swarming_util.GetBotCounts(dimensions_str, None))

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=(None, {
          'code': 1,
          'message': 'error'
      }))
  def testGetBotCountsError(self, _):
    dimensions_str = '?dimensions=os:OS&dimensions=cpu:cpu'
    self.assertEqual({}, swarming_util.GetBotCounts(dimensions_str, None))

  @mock.patch.object(swarming_isolate_util, 'SendRequestToServerWithRetry')
  def testListTasks(self, mock_fn):
    tags_str = '?tags=master:m&tags=buildername:b'
    content1 = {'items': [{'k1': 'v1'}, {'k2': 'v2'}], 'cursor': 'cursor'}
    content2 = {
        'items': [{
            'k3': 'v3'
        }, {
            'k4': 'v4'
        }],
    }
    mock_fn.side_effect = [(json.dumps(content1), None), (json.dumps(content2),
                                                          None)]

    expected_items = [{'k1': 'v1'}, {'k2': 'v2'}, {'k3': 'v3'}, {'k4': 'v4'}]

    self.assertEqual(expected_items, swarming_util.ListTasks(tags_str, None))

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=(None, None))
  def testListTasksNoNewData(self, _):
    tags_str = '?tags=master:m&tags=buildername:b'
    self.assertEqual([], swarming_util.ListTasks(tags_str, None))

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=('{"a":"b"}', None))
  def testListTasksNoItem(self, _):
    tags_str = '?tags=master:m&tags=buildername:b'
    self.assertEqual([], swarming_util.ListTasks(tags_str, None))
