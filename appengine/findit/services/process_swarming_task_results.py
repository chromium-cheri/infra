# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from waterfall import swarming_util


def CheckSwarmingTaskFailureLogForError(failure_log, test_name,
                                        requested_iterations):
  """Checks a swarming tasks' results for errors.

  Args:
    failure_log (dict): The return value of
        swarming_util.GetSwarmingTaskFailureLog, at a minimum expected to
        contain:
        {
            'per_iteration_data': [(dict)],
            'test_locations': (dict),
            ...
        }
    test_name (str): The name of a particular test to check for. Can be None if
        not checking for any particular test, such as for waterfall swarming
        tasks.
    requested_iterations (int): The requested number of iterations the task
        being examined was to have run.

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

  # If a single test is specified and the test exists, each iteration should run
  # to completion and have empty dicts as their outcomes, matching the number of
  # requested iterations.
  test_locations = failure_log.get('test_locations', {})
  if (test_name and test_name in test_locations.keys() and
      len(per_iteration_data) < requested_iterations):
    # The test indeed exists, but the task was unable to run the
    # iterations to completion, likely due to a crash.
    return {
        'code': swarming_util.PER_ITERATION_DATA_MISMATCH,
        'message': 'Failed to determine pass rate of test',
    }

  return None
