# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Functions for operating on test results from swarming reruns for flaky tests.
"""

from libs.test_results import test_results_util


def GetPassFailCountsFromSwarmingRerun(test_results_json):
  """Gets the total number of passes and fails from the test result.

  When counts pass and fail counts for a swarming rerun for a flaky test to
  determine pass rate, always assumes the test is expected to pass,
  regardless what's currently expected for the test in test results.

  So counts results based on pass/fail only, rather than expected/unexpected.

  Args:
    test_results_json(dict): Test results log.

  Returns:
    (int, int) total number of tries and number of successful runs.
  """
  classified_test_results = test_results_util.GetTestResultObject(
      test_results_json).GetClassifiedTestResults()

  # There should be exactly 1 test that was run.
  print classified_test_results
  assert len(classified_test_results.keys()) == 1

  test_name = classified_test_results.keys()[0]
  tries = (classified_test_results[test_name] or {}).get('total_run')

  passes = (classified_test_results[test_name] or {}).get('results', {}).get(
      'passes', {})
  successes = sum(passes.values())

  return tries, successes
