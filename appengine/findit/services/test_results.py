# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module is for general test related operations."""

from common.findit_http_client import FinditHttpClient
from services import gtest
from waterfall import swarming_util

# By default we should use gtest to process test results.
# Later when Findit can support more test types, add new modules in this map.
_TEST_RESULT_MODULE_MAP = {}


def _GetTestResultModule(step_name):
  return _TEST_RESULT_MODULE_MAP.get(step_name, gtest)


def IsTestEnabled(step_name, test_name, task_id):
  """Returns True if the test is enabled, False otherwise."""
  # Get the isolated outputs from the test that was just run.
  isolate_output = swarming_util.GetIsolatedOutputForTask(
      task_id, FinditHttpClient())

  # TODO (crbug/806002): Support other test suites.
  return _GetTestResultModule(step_name).IsTestEnabled(test_name,
                                                       isolate_output)


def RetrieveShardedTestResultsFromIsolatedServer(step_name, list_isolated_data,
                                                 http_client):
  """Gets test results from isolated server and merge the results."""
  shard_results = []
  for isolated_data in list_isolated_data:
    output_json, _ = swarming_util.DownloadTestResults(isolated_data,
                                                       http_client)
    if not output_json:
      # TODO(lijeffrey): Report/handle error returned from _DownloadTestResults.
      return None
    shard_results.append(output_json)

  if len(list_isolated_data) == 1:
    return shard_results[0]
  #TODO(crbug/806002): support other type of tests.

  return _GetTestResultModule(step_name).GetMergedTestResults(shard_results)


def IsTestResultsValid(step_name, test_results_log):
  """Checks if the test result can be used for analysis."""
  return _GetTestResultModule(step_name).IsTestResultsValid(test_results_log)


def GetFailedTestsInformation(step_name, test_results_log):
  """arses the json data to get all the reliable failures' information."""
  return _GetTestResultModule(step_name).GetFailedTestsInformation(
      test_results_log)


def GetConsistentTestFailureLog(step_name, test_results_log):
  """Analyzes the archived test json results and extract reliable failures."""
  return _GetTestResultModule(step_name).GetConsistentTestFailureLog(
      test_results_log)


def IsStepSupported(step_name, test_results_log):
  """Checks if the step is being supported right now."""
  return _GetTestResultModule(step_name).IsStepSupported(test_results_log)


def IsTaskHasUsefulResult(step_name, test_results_log):
  """Checks if the log contains useful information."""
  return _GetTestResultModule(step_name).IsTaskHasUsefulResult(test_results_log)


def GetTestsRunStatuses(step_name, test_results_log):
  """Parses test results and gets accumulated test run statuses."""
  return _GetTestResultModule(step_name).GetTestsRunStatuses(test_results_log)


def CheckTestOutputIsValid(step_name, test_results_log):
  """Checks if test output log is valid."""
  return _GetTestResultModule(step_name).CheckTestOutputIsValid(
      test_results_log)


def DoesTestExist(step_name, test_results_log, test_name):
  """Checks if the test exists in log."""
  return _GetTestResultModule(step_name).DoesTestExist(test_results_log,
                                                       test_name)


def RemovePlatformFromStepName(step_name):
  return _GetTestResultModule(step_name).RemovePlatformFromStepName(step_name)
