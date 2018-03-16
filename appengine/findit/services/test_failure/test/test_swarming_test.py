# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock

from infra_api_clients.swarming.swarming_task_request import SwarmingTaskRequest
from libs import analysis_status
from model.wf_swarming_task import WfSwarmingTask
from services import swarming
from services.test_failure import test_swarming
from waterfall.test import wf_testcase


class TestSwarmingTest(wf_testcase.WaterfallTestCase):

  def testNeedANewSwarmingTaskCreateANewOne(self):
    need, swarming_task = test_swarming._NeedANewSwarmingTask(
        'm', 'b', 1, 's', False)
    self.assertTrue(need)
    self.assertIsNotNone(swarming_task)

  def testNeedANewSwarmingTaskForce(self):
    swarming_task = WfSwarmingTask.Create('m', 'b', 2, 's')
    swarming_task.status = analysis_status.ERROR
    swarming_task.put()
    need, swarming_task = test_swarming._NeedANewSwarmingTask(
        'm', 'b', 2, 's', True)
    self.assertTrue(need)
    self.assertEqual(analysis_status.PENDING, swarming_task.status)

  def testNotNeedANewSwarmingTask(self):
    swarming_task = WfSwarmingTask.Create('m', 'b', 3, 's')
    swarming_task.status = analysis_status.ERROR
    swarming_task.put()
    need, _ = test_swarming._NeedANewSwarmingTask('m', 'b', 3, 's', False)
    self.assertFalse(need)

  @mock.patch.object(swarming, 'CreateNewSwarmingTaskRequest')
  def testCreateNewSwarmingTaskRequestForSwarmingRerun(self, mock_fn):
    new_request_json = {
        'expiration_secs':
            3600,
        'name':
            'findit/ref_task_id/ref_task_id/2018-03-15 00:00:00 000000',
        'parent_task_id':
            '',
        'priority':
            25,
        'properties': {
            'command':
                'cmd',
            'dimensions': [{
                'key': 'k',
                'value': 'v'
            }],
            'env': [{
                'key': 'a',
                'value': '1'
            },],
            'execution_timeout_secs':
                10,
            'extra_args': [
                '--flag=value',
                '--gtest_filter=a.b:a.c',
                '--gtest_repeat=30',
                '--test-launcher-retry-limit=0',
                '--gtest_also_run_disabled_tests',
            ],
            'grace_period_secs':
                30,
            'idempotent':
                False,
            'inputs_ref': {
                'a': 1,
                'isolated': 'sha'
            },
            'io_timeout_secs':
                1200,
        },
        'tags': [
            'ref_master:m',
            'ref_buildername:b',
            'ref_buildnumber:4',
            'ref_stepname:s',
            'ref_task_id:ref_task_id',
            'ref_name:test',
        ],
        'user':
            '',
        'pubsub_auth_token':
            'auth_token',
        'pubsub_topic':
            'projects/findit-for-me/topics/swarm',
        'pubsub_userdata':
            json.dumps({
                'Message-Type': 'SwarmingTaskStatusChange',
                'Notification-Id': 'runner_id'
            }),
    }
    mock_fn.return_value = SwarmingTaskRequest.Deserialize(new_request_json)
    new_request_json['tags'].append('purpose:identify-flake')
    final_new_request = test_swarming.CreateNewSwarmingTaskRequest(
        'runner_id', 'ref_task_id', {}, 'm', 'b', 4, 's', ['test'], 30)
    self.assertEqual(new_request_json, final_new_request.Serialize())

  def testTriggerSwarmingTaskNoNeed(self):
    swarming_task = WfSwarmingTask.Create('m', 'b', 5, 's')
    swarming_task.task_id = 'task_id'
    swarming_task.put()
    task_id, error = test_swarming.TriggerSwarmingTask('runner_id', 'm', 'b', 5,
                                                       's', ['test'])
    self.assertEqual('task_id', task_id)
    self.assertIsNone(error)

  @mock.patch.object(test_swarming, 'FinditHttpClient', return_value=None)
  @mock.patch.object(
      swarming, 'TriggerSwarmingTask', return_value=('new_task_id', None))
  @mock.patch.object(
      test_swarming, 'CreateNewSwarmingTaskRequest', return_value='new_request')
  @mock.patch.object(
      swarming,
      'GetReferredSwarmingTaskRequestInfo',
      return_value=('task_id', 'ref_request'))
  def testTriggerSwarmingTask(self, mock_ref, mock_create, mock_trigger, _):
    runner_id = 'runner_id'
    master_name = 'm'
    builder_name = 'b'
    build_number = 6
    step_name = 's'
    tests = ['test']
    task_id, error = test_swarming.TriggerSwarmingTask(
        runner_id, master_name, builder_name, build_number, step_name, tests)
    self.assertEqual('new_task_id', task_id)
    self.assertIsNone(error)

    swarming_task = WfSwarmingTask.Get('m', 'b', 6, 's')
    self.assertEqual('new_task_id', swarming_task.task_id)

    mock_ref.assert_called_once_with(master_name, builder_name, build_number,
                                     step_name, None)
    mock_create.assert_called_once_with(runner_id, 'task_id', 'ref_request',
                                        master_name, builder_name, build_number,
                                        step_name, tests, 10)
    mock_trigger.assert_called_once_with('new_request', None)
