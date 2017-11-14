# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from waterfall import swarming_util


def CheckSwarmingTaskFailureLogForError(failure_log):
  """Checks a swarming tasks' result failure log for errors based on contents.

    1. The result log must exist.
    2. per_iteration_data must exist and be non-empty.
    3. all_tests must exist and be non-empty.

    This function should check to ensure result_log contains all necessary
    information in order to determine a test's pass rate, or return an error
    indicating the data in result_log is unusable.

  Args:
    failure_log (dict): The return value of
        swarming_util.GetSwarmingTaskFailureLog, at a minimum expected to
        contain:
        {
            'per_iteration_data': [(dict)],
            'test_locations': (dict),
            ...
        }

  Returns:
    (dict): None if no error, or a dict in the format:
        {
            'code': (int),
            'message': (str),
        }
  """
  # The failure log must exist.
  if not failure_log:
    return {
        'code': swarming_util.NO_OUTPUT_JSON,
        'message': 'No swarming task failure log',
    }

  # The failure log must contain the field 'per_iteration_data' containing each
  # test iteration's outcome.
  per_iteration_data = failure_log.get('per_iteration_data')
  if not per_iteration_data:
    return {
        'code': swarming_util.NO_PER_ITERATION_DATA,
        'message': 'per_iteration_data is empty or missing',
    }

  # The failure log must contain the field 'all_tests'.
  all_tests = failure_log.get('all_tests')
  if not all_tests:
    return {
        'code': swarming_util.NO_TESTS,
        'message': 'all_tests is empty or missing'
    }

  return None


def DoesTestExist(result_log, test_name):
  """Determines whether test_name is in result_log's 'all_tests' field.

  Args:
    result_log (dict): The output of swarming_util.GetSwarmingTaskFailureLog
        expected to be in the format:
        {
            'all_tests': [(str)],
            ...,
        }
    test_name (str): The name of the test to check.

  Returns:
    True if the test exists according to result_log, False otherwise.
  """
  return test_name in result_log.get('all_tests', [])
