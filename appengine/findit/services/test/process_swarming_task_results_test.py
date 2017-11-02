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
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            None, 't', 100))

  def testCheckSwarmingTaskFailureLogForErrorNoPerIterationData(self):
    failure_log = {'blabla': 'blabla'}
    expected_error = {
        'code': swarming_util.NO_PER_ITERATION_DATA,
        'message': 'per_iteration_data is empty or missing',
    }
    self.assertEqual(
        expected_error,
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log, 't', 100))

  def testCheckSwarmingTaskFailureLogForErrorPerIterationDataMismatch(self):
    requested_iterations = 2
    test_name = 't'
    failure_log = {
        'per_iteration_data': [{}],
        'test_locations': {
            test_name: {
                'file': 'f',
                'line': 1
            }
        }
    }
    expected_error = {
        'code': swarming_util.PER_ITERATION_DATA_MISMATCH,
        'message': 'Failed to determine pass rate of test',
    }
    self.assertEqual(
        expected_error,
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log, test_name, requested_iterations))

  def testCheckSwarmingTaskFailureLogForErrorNoError(self):
    requested_iterations = 2
    test_name = 't'
    failure_log = {
        'per_iteration_data': [{}, {}],
        'test_locations': {
            test_name: {
                'file': 'f',
                'line': 1
            }
        }
    }
    self.assertIsNone(
        process_swarming_task_results.CheckSwarmingTaskFailureLogForError(
            failure_log, test_name, requested_iterations))
