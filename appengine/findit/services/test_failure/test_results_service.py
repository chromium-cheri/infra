# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Provides fuctions for Findit's special operations on test results."""


def UseTestLocationAsTestFailureLogIfNoFailureLog(
    test_results_object, failed_test_log, reliable_failed_tests):
  """Uses test location as test failure log if there is no failure log.

  In the case where we have found reliable failed tests but no failure log, use
  test locations as failure log.

  Args:
    test_results_object(BaseTestResults): Test result object.
    failed_test_log(dict): failure logs for each reliable failed test.
    reliable_failed_tests(dict): Reliable failed tests.

  Returns:
    An updated failure_test_log.
  """
  for test_name in reliable_failed_tests:
    if not failed_test_log.get(test_name):
      # No failure log for this test.
      test_location, _ = test_results_object.GetTestLocation(test_name)

      failed_test_log[test_name] = test_location['file']

  return failed_test_log
