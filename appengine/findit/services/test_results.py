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
  return _GetTestResultModule(step_name).IsTestEnabled(
      test_name, isolate_output)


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
