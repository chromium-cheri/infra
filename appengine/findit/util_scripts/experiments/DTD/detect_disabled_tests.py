# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api
remote_api.EnableFinditRemoteApi()

from google.appengine.ext import ndb

from common.swarmbucket import swarmbucket
from disabled_test import DisabledTest
from gae_libs import appengine_util
from model.flake.flake import Flake
from services import bigquery_helper

_CONFIGURATION_INDEX = 3
_LUCI_CHROMIUM_CI = swarmbucket.GetBuilders("luci.chromium.ci")
_LUCI_CHROMIUM_TRY = swarmbucket.GetBuilders("luci.chromium.try")


def _ExecuteQuery(parameters=None):
  path = 'util_scripts/experiments/DTD/disabled_test_query.sql'
  with open(path) as f:
    query = f.read()

  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query, parameters=parameters)

  if not success:
    logging.error('Failed executing the query to detect disabled tests.')
    return None

  logging.info('Fetched rows for disabled tests from BigQuery.')
  return rows


def _IdentifyTestConfiguration(builder_name):
  """Identifies configuration of a test run based on builder_name."""
  if builder_name in _LUCI_CHROMIUM_CI:
    configuration = _LUCI_CHROMIUM_CI[builder_name]['swarming_dimensions'][
        _CONFIGURATION_INDEX]
  elif builder_name in _LUCI_CHROMIUM_TRY:
    configuration = _LUCI_CHROMIUM_TRY[builder_name]['swarming_dimensions'][
        _CONFIGURATION_INDEX]
  else:
    configuration = None
  return configuration


def _AddDisabledVariant(disabled_test, builder_name):
  """Adds a variant for which a test is disabled to a disabled_test entity."""
  disabled_variant = _IdentifyTestConfiguration(builder_name)
  disabled_test.disabled_variants.add(disabled_variant)


# Cleaning the Datastore
def _VerifyDisabled(local_tests, disabled_test_key, disabled_test_variant):
  """Verifies if a test is still disabled in latest query."""
  if disabled_test_key in local_tests:
    if disabled_test_variant in local_tests[
        disabled_test_key].disabled_variants:
      return True
  else:
    return False


def _RemoveNoLongerDisabledTests(local_tests):
  """Removes test variants which are no longer disabled from Datastore."""
  disabled_tests = DisabledTest.query().fetch()

  for disabled_test in disabled_tests:
    no_longer_disabled_variants = set()

    for disabled_variant in disabled_test.disabled_variants:
      if not _VerifyDisabled(local_tests, disabled_test.key, disabled_variant):
        no_longer_disabled_variants.add(disabled_variant)

    if bool(no_longer_disabled_variants):
      disabled_test.disabled_variants -= no_longer_disabled_variants


def _CreateLocalTests(row, local_tests):
  """Creates a DisabledTest entity for a row fetched from BigQuery."""

  build_number = row['build_number']
  builder_name = row['builder_name']
  step_name = row['step_name']
  test_name = row['path']
  master_name = row['master_name']
  normalized_step_name = Flake.NormalizeStepName(step_name, master_name,
                                                 builder_name, build_number)
  normalized_test_name = Flake.NormalizeTestName(test_name, step_name)
  luci_project = 'chromium'

  disabled_test_key = DisabledTest._CreateKey(
      luci_project, normalized_step_name, normalized_test_name)

  # Verifies if already exists in local_tests, otherwise creates a new enity
  if disabled_test_key not in local_tests:
    disabled_test = DisabledTest.Create(luci_project, normalized_step_name,
                                        normalized_test_name, set())
    local_tests[disabled_test_key] = disabled_test

  # Add disabled variant to local test
  _AddDisabledVariant(local_tests[disabled_test_key], builder_name)

  return disabled_test


def _StoreMultipleLocalTests(local_tests):
  """Stores multiple DisabledTest entities.

  NOTE: This method doesn't overwrite existing entities.

  Args:
    local_tests: A dictionary of Model entities in local memory of
    the format {test_key: DisabledTest entity}

  """

  local_tests_keys = local_tests.keys()

  # get_multi returns a list, and a list item is None if the key wasn't found.
  remote_tests = ndb.get_multi(local_tests_keys)

  # Determines if each test is already in datastore or not
  non_existent_test_keys = []
  existent_test_keys = []

  for i in range(len(local_tests_keys)):  # pylint: disable=consider-using-enumerate
    if not remote_tests[i]:
      non_existent_test_keys.append(local_tests_keys[i])
    else:
      existent_test_keys.append(local_tests_keys[i])

  non_existent_local_tests = [
      local_tests[key] for key in non_existent_test_keys
  ]

  existent_local_tests = [local_tests[key] for key in existent_test_keys]

  #Adds non-existent tests to the datastore
  ndb.put_multi(non_existent_local_tests)

  #Updates existent tests with new disabled variants
  for disabled_test in existent_local_tests:
    disabled_test.disabled_variants |= local_tests[disabled_test
                                                   .key].disabled_variants


def ProcessQueryForDisabledTests():
  rows = _ExecuteQuery()

  # Stores disabled tests from latest test run locally
  local_tests = {}  # {disabled_test_key: DisabledTest entity}
  for row in rows:
    _CreateLocalTests(row, local_tests)
  _StoreMultipleLocalTests(local_tests)
  _RemoveNoLongerDisabledTests(local_tests)


if __name__ == '__main__':
  ProcessQueryForDisabledTests()
