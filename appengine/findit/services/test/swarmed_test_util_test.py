# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock
import time

from dto.test_location import TestLocation
from infra_api_clients.swarming import swarming_util
from infra_api_clients.swarming.swarming_task_request import SwarmingTaskRequest
from libs import analysis_status
from model.wf_swarming_task import WfSwarmingTask
from services import constants
from services import gtest
from services import isolate
from services import swarmed_test_util
from services import test_results
from waterfall import waterfall_config
from waterfall.test import wf_testcase


class SwarmedTestUtilTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(
      swarmed_test_util, 'GetTestResultForSwarmingTask', return_value={})
  def testGetTestLocationNoTestLocations(self, _):
    self.assertIsNone(swarmed_test_util.GetTestLocation('task', 'test'))

  @mock.patch.object(gtest, 'IsTestResultsInExpectedFormat', return_value=True)
  @mock.patch.object(swarmed_test_util, 'GetTestResultForSwarmingTask')
  def testGetTestLocation(self, mock_get_isolated_output, _):
    test_name = 'test'
    expected_test_location = {
        'line': 123,
        'file': '/path/to/test_file.cc',
    }
    mock_get_isolated_output.return_value = {
        'test_locations': {
            test_name: expected_test_location,
        }
    }

    self.assertEqual(
        TestLocation.FromSerializable(expected_test_location),
        swarmed_test_util.GetTestLocation('task', test_name))

  @mock.patch.object(
      isolate,
      'DownloadFileFromIsolatedServer',
      return_value=(json.dumps({
          'all_tests': ['test1']
      }), None))
  def testGetOutputJsonByOutputsRef(self, _):
    outputs_ref = {
        'isolatedserver': 'isolated_server',
        'namespace': 'default-gzip',
        'isolated': 'shard1_isolated'
    }

    result, error = swarmed_test_util.GetOutputJsonByOutputsRef(
        outputs_ref, None)

    self.assertEqual({'all_tests': ['test1']}, result)
    self.assertIsNone(error)

  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'outputs_ref': 'ref',
          'state': constants.STATE_COMPLETED
      }, None))
  @mock.patch.object(
      swarmed_test_util,
      'GetOutputJsonByOutputsRef',
      return_value=(None, 'error'))
  def testGetTestResultForSwarmingTaskIsolatedError(self, *_):
    self.assertIsNone(
        swarmed_test_util.GetTestResultForSwarmingTask(None, None))

  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'state': constants.STATE_COMPLETED
      }, None))
  def testGetTestResultForSwarmingTaskNoOutputRef(self, _):
    self.assertIsNone(
        swarmed_test_util.GetTestResultForSwarmingTask(None, None))

  @mock.patch.object(
      swarming_util, 'GetSwarmingTaskResultById', return_value=(None, 'error'))
  def testGetTestResultForSwarmingTaskDataError(self, _):
    self.assertIsNone(
        swarmed_test_util.GetTestResultForSwarmingTask(None, None))

  @mock.patch.object(test_results, 'IsTestResultsValid', return_value=True)
  @mock.patch.object(
      swarmed_test_util,
      'GetOutputJsonByOutputsRef',
      return_value=('content', None))
  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'outputs_ref': 'ref',
          'state': constants.STATE_COMPLETED
      }, None))
  def testGetTestResultForSwarmingTask(self, mock_fn, *_):
    task_id = '2944afa502297110'
    result = swarmed_test_util.GetTestResultForSwarmingTask(task_id, None)

    self.assertEqual('content', result)
    mock_fn.assert_called_once_with('chromium-swarm.appspot.com', task_id, None)

  @mock.patch.object(
      swarmed_test_util,
      'GetTestResultForSwarmingTask',
      return_value='test_result_log')
  @mock.patch.object(test_results, 'IsTestEnabled', return_value=True)
  def testIsTestEnabled(self, *_):
    self.assertTrue(swarmed_test_util.IsTestEnabled('test', '123'))

  def testRetrieveShardedTestResultsFromIsolatedServerNoLog(self):
    self.assertEqual(
        [],
        swarmed_test_util.RetrieveShardedTestResultsFromIsolatedServer([],
                                                                       None))

  @mock.patch.object(gtest, 'IsTestResultsInExpectedFormat', return_value=True)
  @mock.patch.object(isolate, 'DownloadFileFromIsolatedServer')
  def testRetrieveShardedTestResultsFromIsolatedServer(self, mock_data, _):
    isolated_data = [{
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }, {
        'digest': 'shard2_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }]

    mock_data.side_effect = [(json.dumps({
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test1': [{
                'output_snippet': '[ RUN ] test1.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }), 200), (json.dumps({
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test2': [{
                'output_snippet': '[ RUN ] test2.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }), 200)]
    result = swarmed_test_util.RetrieveShardedTestResultsFromIsolatedServer(
        isolated_data, None)
    expected_result = {
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test1': [{
                'output_snippet': '[ RUN ] test1.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }],
            'test2': [{
                'output_snippet': '[ RUN ] test2.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }

    self.assertEqual(expected_result, result)

  @mock.patch.object(gtest, 'IsTestResultsInExpectedFormat', return_value=True)
  @mock.patch.object(isolate, 'DownloadFileFromIsolatedServer')
  def testRetrieveShardedTestResultsFromIsolatedServerOneShard(
      self, mock_data, _):
    isolated_data = [{
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }]
    data_json = {'all_tests': ['test'], 'per_iteration_data': []}
    data_str = json.dumps(data_json)
    mock_data.return_value = (data_str, 200)

    result = swarmed_test_util.RetrieveShardedTestResultsFromIsolatedServer(
        isolated_data, None)

    self.assertEqual(data_json, result)

  @mock.patch.object(gtest, 'IsTestResultsInExpectedFormat', return_value=True)
  @mock.patch.object(isolate, 'DownloadFileFromIsolatedServer')
  def testRetrieveShardedTestResultsFromIsolatedServerFailed(
      self, mock_data, _):
    isolated_data = [{
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }]
    mock_data.return_value = (None, 404)

    result = swarmed_test_util.RetrieveShardedTestResultsFromIsolatedServer(
        isolated_data, None)

    self.assertIsNone(result)

  def testGetSwarmingTaskId(self):
    swarming_task = WfSwarmingTask.Create('m', 'b', 123, 's')
    swarming_task.task_id = 'task_id'
    swarming_task.put()

    self.assertEqual('task_id',
                     swarmed_test_util.GetSwarmingTaskId(
                         swarming_task.key.urlsafe()))

  def testGetSwarmingTaskIdNoTask(self):
    swarming_task = WfSwarmingTask.Create('m', 'b', 200, 's')
    swarming_task.put()
    key = swarming_task.key.urlsafe()
    swarming_task.key.delete()
    with self.assertRaises(Exception):
      swarmed_test_util.GetSwarmingTaskId(key)

  @mock.patch.object(
      waterfall_config,
      'GetSwarmingSettings',
      return_value={
          'get_swarming_task_id_wait_seconds': 0,
          'get_swarming_task_id_timeout_seconds': -1
      })
  def testGetSwarmingTaskIdTimeOut(self, _):
    swarming_task = WfSwarmingTask.Create('m', 'b', 123, 's')
    swarming_task.put()
    with self.assertRaises(Exception):
      swarmed_test_util.GetSwarmingTaskId(swarming_task.key.urlsafe())

  def testWaitingForTheTaskId(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 1
    step_name = 's'

    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.status = analysis_status.PENDING
    swarming_task.put()

    def MockedSleep(*_):
      swarming_task = WfSwarmingTask.Get(master_name, builder_name,
                                         build_number, step_name)
      self.assertEqual(analysis_status.PENDING, swarming_task.status)
      swarming_task.status = analysis_status.RUNNING
      swarming_task.task_id = 'task_id'
      swarming_task.put()

    self.mock(time, 'sleep', MockedSleep)

    self.assertEqual('task_id',
                     swarmed_test_util.GetSwarmingTaskId(
                         swarming_task.key.urlsafe()))

  def testOnSwarmingTaskTriggered(self):
    task = WfSwarmingTask.Create('m', 'b', 123, 's')
    task.put()
    task_id = 'task_id'
    tests = ['t']
    iterations = 100
    new_request = {
        'expiration_secs':
            '3600',
        'name':
            'findit/ref_task_id/ref_task_id/2018-03-15 00:00:00 000000',
        'parent_task_id':
            '',
        'priority':
            '25',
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
                '10',
            'extra_args': [
                '--flag=value',
                '--gtest_filter=a.b:a.c',
                '--gtest_repeat=30',
                '--test-launcher-retry-limit=0',
                '--gtest_also_run_disabled_tests',
            ],
            'grace_period_secs':
                '30',
            'idempotent':
                False,
            'inputs_ref': {
                'isolatedserver': 'isolatedserver',
                'isolated': 'sha'
            },
            'io_timeout_secs':
                '1200',
        },
        'tags': [
            'ref_master:m',
            'ref_buildername:b',
            'ref_buildnumber:4',
            'ref_stepname:s',
            'ref_name:test',
        ],
        'user':
            '',
        'pubsub_auth_token':
            'auth_token',
        'pubsub_topic':
            'projects/app-id/topics/swarming',
        'pubsub_userdata':
            json.dumps({
                'runner_id': 'runner_id'
            }),
    }
    swarmed_test_util.OnSwarmingTaskTriggered(
        task, task_id, tests, iterations,
        SwarmingTaskRequest.FromSerializable(new_request))

    task = WfSwarmingTask.Get('m', 'b', 123, 's')
    self.assertEqual(task.task_id, task_id)

  @mock.patch.object(
      swarming_util, 'GetSwarmingTaskResultById', return_value=(None, 'error'))
  def testGetSwarmingTaskDataNoData(self, _):
    self.assertEqual((None, None, 'error'),
                     swarmed_test_util.GetSwarmingTaskData('task_id', None))

  @mock.patch.object(constants, 'GenerateError', return_value='error')
  @mock.patch.object(
      swarmed_test_util,
      'GetOutputJsonByOutputsRef',
      return_value=('content', None))
  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'state': constants.STATE_COMPLETED,
          'outputs_ref': 'outputs_ref'
      }, None))
  def testGetSwarmingTaskDataTestResultInvalid(self, *_):
    self.assertEqual((constants.STATE_COMPLETED, None, 'error'),
                     swarmed_test_util.GetSwarmingTaskData('task_id', None))

  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'state': 'BOT_DIED',
          'outputs_ref': 'outputs_ref'
      }, None))
  def testGetSwarmingTaskDataFailedState(self, _):
    error = {'code': constants.BOT_DIED, 'message': 'BOT_DIED'}
    self.assertEqual(('BOT_DIED', None, error),
                     swarmed_test_util.GetSwarmingTaskData('task_id', None))

  @mock.patch.object(
      swarming_util,
      'GetSwarmingTaskResultById',
      return_value=({
          'state': constants.STATE_RUNNING,
          'outputs_ref': 'outputs_ref'
      }, None))
  def testGetSwarmingTaskDataRunning(self, _):
    self.assertEqual((constants.STATE_RUNNING, None, None),
                     swarmed_test_util.GetSwarmingTaskData('task_id', None))

  def testOnSwarmingTaskErrorShouldCompletePipeline(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 11
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    error = {'code': 1, 'message': 'error'}
    swarmed_test_util.OnSwarmingTaskError(swarming_task, error)

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual(error, swarming_task.error)
    self.assertEqual(analysis_status.ERROR, swarming_task.status)

  def testOnSwarmingTaskErrorShouldNotCompletePipeline(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 12
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    error = {'code': 1, 'message': 'error'}
    swarmed_test_util.OnSwarmingTaskError(swarming_task, error, False)

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual(error, swarming_task.error)
    self.assertEqual(analysis_status.PENDING, swarming_task.status)

  @mock.patch.object(
      test_results, 'GetTestsRunStatuses', return_value='tests_statuses')
  def testOnSwarmingTaskCompleted(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 13
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    swarmed_test_util.OnSwarmingTaskCompleted(swarming_task, 'output_json')

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual('tests_statuses', swarming_task.tests_statuses)
    self.assertEqual(analysis_status.COMPLETED, swarming_task.status)

  def testOnSwarmingTaskRunning(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 14
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    swarmed_test_util.OnSwarmingTaskRunning(swarming_task)

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual(analysis_status.RUNNING, swarming_task.status)

  @mock.patch.object(
      test_results, 'GetTestsRunStatuses', return_value='tests_statuses')
  @mock.patch.object(
      swarmed_test_util,
      'GetSwarmingTaskData',
      return_value=(constants.STATE_COMPLETED, 'content', None))
  def testOnSwarmingTaskTimeoutGotResult(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 15
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    swarmed_test_util.OnSwarmingTaskTimeout(swarming_task, 'task_id')

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual(analysis_status.COMPLETED, swarming_task.status)
    self.assertEqual('tests_statuses', swarming_task.tests_statuses)
    self.assertEqual({
        'code': constants.TIMED_OUT,
        'message': 'Process swarming task result timed out'
    }, swarming_task.error)

  @mock.patch.object(
      swarmed_test_util,
      'GetSwarmingTaskData',
      return_value=(None, None, 'error'))
  def testOnSwarmingTaskTimeout(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 16
    step_name = 's'
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.put()
    swarmed_test_util.OnSwarmingTaskTimeout(swarming_task, 'task_id')

    swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                       step_name)
    self.assertEqual(analysis_status.ERROR, swarming_task.status)
    self.assertEqual({
        'code': constants.TIMED_OUT,
        'message': 'Process swarming task result timed out'
    }, swarming_task.error)
