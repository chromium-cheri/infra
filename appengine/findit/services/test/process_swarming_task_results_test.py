# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from services import process_swarming_task_results
from waterfall import swarming_util
from waterfall.test import wf_testcase


class ProcessSwarmingTaskResultsTest(wf_testcase.WaterfallTestCase):

  def testCheckSwarmingTaskFailureLogForErrorNoFailureLog(self):
    expected_error = {
        'code': swarming_util.NO_OUTPUT_JSON,
        'message': 'No swarming task failure log',
    }
    self.assertEqual(
        expected_error,
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(None))

  def testCheckSwarmingTaskFailureLogForErrorNoPerIterationData(self):
    failure_log = {'blabla': 'blabla'}
    expected_error = {
        'code': swarming_util.NO_PER_ITERATION_DATA,
        'message': 'per_iteration_data is empty or missing',
    }
    self.assertEqual(
        expected_error,
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log))

  def testCheckSwarmingTaskFailureLogForErrorNoTests(self):
    failure_log = {'per_iteration_data': [{}]}
    expected_error = {
        'code': swarming_util.NO_TESTS,
        'message': 'all_tests is empty or missing'
    }
    self.assertEqual(
        expected_error,
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log))

  def testCheckSwarmingTaskFailureLogForErrorNoError(self):
    failure_log = {'per_iteration_data': [{}, {}], 'all_tests': ['t']}
    self.assertIsNone(
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log))

  def testDoesTestExist(self):
    existing_test_name = 'test'
    nonexistent_test_name = 'nonexistent_test'
    failure_log = {
        'per_iteration_data': [{}, {}],
        'all_tests': [existing_test_name]
    }
    self.assertTrue(
        process_swarming_task_results.DoesTestExist(failure_log,
                                                    existing_test_name))
    self.assertFalse(
        process_swarming_task_results.DoesTestExist(failure_log,
                                                    nonexistent_test_name))
