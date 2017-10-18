# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest
import json

from model import swarming_task_request


class SwarmingTaskRequestTest(unittest.TestCase):

  def testCreate(self):
    request = swarming_task_request.SwarmingTaskRequest.Create(
        taskqueue_state=swarming_task_request.SwarmingTaskState.SCHEDULED,
        user='user',
        name='name',
        task_id='task_id',
        parent_task_id='parent_task_id',
        priority=100,
        tags=['tag1', 'tag2'])
    self.assertEqual(request.taskqueue_state,
                     swarming_task_request.SwarmingTaskState.SCHEDULED)
    self.assertEqual(request.user, 'user')
    self.assertEqual(request.name, 'name')
    self.assertEqual(request.task_id, 'task_id')
    self.assertEqual(request.parent_task_id, 'parent_task_id')
    self.assertEqual(request.priority, 100)
    self.assertEqual(request.tags, ['tag1', 'tag2'])

  def testDeserialize(self):
    data = {
        'expiration_secs': 50,
        'name': 'a swarming task',
        'parent_task_id': 'jsalf',
        'priority': 150,
        'tags': ['a'],
        'user': 'someone',
        'pubsub_topic': 'topic',
        'pubsub_auth_token': 'token',
        'pubsub_userdata': 'data',
        'properties': {
            'command': 'path/to/binary',
            'dimensions': [{
                'key': 'cpu',
                'value': 'x86-64',
            },],
            'env': [{
                'key': 'name',
                'value': '1',
            },],
            'execution_timeout_secs': 10,
            'grace_period_secs': 5,
            'extra_args': ['--arg=value'],
            'idempotent': True,
            'inputs_ref': {
                'namespace': 'default-gzip',
                'isolated': 'a-hash',
            },
            'io_timeout_secs': 10,
        },
    }

    # This will raise an AssertionException when it fails.
    swarming_task_request.SwarmingTaskRequest.Deserialize(json.dumps(data))

  def testSerializeAndDeserialize(self):
    data = {
        'expiration_secs': 50,
        'name': 'a swarming task',
        'parent_task_id': 'jsalf',
        'priority': 150,
        'tags': ['a'],
        'user': 'someone',
        'pubsub_topic': 'topic',
        'pubsub_auth_token': 'token',
        'pubsub_userdata': 'data',
        'properties': {
            'command': 'path/to/binary',
            'dimensions': [{
                'key': 'cpu',
                'value': 'x86-64',
            },],
            'env': [{
                'key': 'name',
                'value': '1',
            },],
            'execution_timeout_secs': 10,
            'grace_period_secs': 5,
            'extra_args': ['--arg=value'],
            'idempotent': True,
            'inputs_ref': {
                'namespace': 'default-gzip',
                'isolated': 'a-hash',
            },
            'io_timeout_secs': 10,
        },
    }

    task = swarming_task_request.SwarmingTaskRequest.Deserialize(
        json.dumps(data))
    self.assertAlmostEqual(
        json.loads(json.dumps(data)), json.loads(task.Serialize()))
