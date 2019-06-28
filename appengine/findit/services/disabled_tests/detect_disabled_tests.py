# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import re

from google.appengine.ext import ndb

from common.swarmbucket import swarmbucket
from gae_libs import appengine_util
from model.flake.flake import Flake
from model.luci_test import LuciTest
from services import bigquery_helper

_LUCI_CHROMIUM_CI_BUCKET = 'luci.chromium.ci'
_LUCI_CHROMIUM_TRY_BUCKET = 'luci.chromium.ci'
_OS_CONFIGURATION_PATTERN = re.compile(r'^[os]')


def _ExecuteQuery(parameters=None):
  path = os.path.realpath(
      os.path.join(__file__, os.path.pardir, 'disabled_tests.sql'))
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
  luci_chromium_ci_builders = swarmbucket.GetBuilders(_LUCI_CHROMIUM_CI_BUCKET)
  luci_chromium_try_builders = swarmbucket.GetBuilders(
      _LUCI_CHROMIUM_TRY_BUCKET)

  if builder_name in luci_chromium_ci_builders:
    swarming_dimensions = luci_chromium_ci_builders[builder_name][
        'swarming_dimensions']
  elif builder_name in luci_chromium_try_builders:
    swarming_dimensions = luci_chromium_try_builders[builder_name][
        'swarming_dimensions']
  else:
    return None

  for dimension in swarming_dimensions:
    # ie. 'os:Ubuntu-16.04'
    configuration = re.search(_OS_CONFIGURATION_PATTERN, dimension)
    if configuration:
      return dimension
  return None


def _AddDisabledVariant(test, builder_name):
  """Adds a variant for which a test is disabled to a local LuciTest entity.

  Args:
    builder_name: used to identify the configuration of the disabled test.

  """
  disabled_configuration = _IdentifyTestConfiguration(builder_name)
  disabled_variant = (disabled_configuration,)
  test.disabled_variants.add(disabled_variant)


def _RemoveNoLongerDisabledTests(local_tests):
  """Removes test variants which are no longer disabled from the datastore.

  NOTE: This method doesn't overwrite existing entities.

  Args:
    local_tests: A dictionary of Model entities in local memory of
    the format {LuciTest.key: LuciTest entity}
  
  Returns:
    The number of disabled test variants that were removed from the datastore.

  """

  def _IsTestDisabled(test_key, disabled_test_variant):
    if test_key in local_tests and disabled_test_variant in local_tests[
        test_key].disabled_variants:
      return True
    return False

  removed_test_variants = 0
  max_batch_size = 1000
  cursor = None
  more = True

  while more:
    remote_tests, cursor, more = LuciTest.query().fetch_page(
        max_batch_size, start_cursor=cursor)
    updated_tests = []

    for remote_test in remote_tests:
      no_longer_disabled_variants = set()

      for remote_disabled_variant in remote_test.disabled_variants:
        if not _IsTestDisabled(remote_test.key, remote_disabled_variant):
          no_longer_disabled_variants.add(remote_disabled_variant)

      if no_longer_disabled_variants:
        remote_test.disabled_variants -= no_longer_disabled_variants
        updated_tests.append(remote_test)
        removed_test_variants += len(no_longer_disabled_variants)

    if updated_tests:
      ndb.put_multi(updated_tests)
    return removed_test_variants


def _CreateLocalTests(row, local_tests):
  """Creates a LuciTest entity for a row fetched from BigQuery."""

  build_number = row['build_number']
  builder_name = row['builder_name']
  step_name = row['step_name']
  test_name = row['test_name']
  master_name = row['master_name']
  normalized_step_name = Flake.NormalizeStepName(step_name, master_name,
                                                 builder_name, build_number)
  normalized_test_name = Flake.NormalizeTestName(test_name, step_name)

  test_key = LuciTest._CreateKey(normalized_step_name, normalized_test_name)

  # Checks if already exists in local_tests, otherwise creates new enity.
  if test_key in local_tests:
    #newly detected test
    test = local_tests[test_key]
  else:
    #newly detecter variants
    test = LuciTest.Create(
        normalized_step_name=normalized_step_name,
        normalized_test_name=normalized_test_name,
        disabled_variants=set())
    local_tests[test_key] = test

  # Add disabled variant to local disabled test
  _AddDisabledVariant(local_tests[test_key], builder_name)
  return test


def _StoreMultipleLocalTests(local_tests):
  """Stores multiple LuciTest entities.

  NOTE: This method doesn't overwrite existing entities.

  Args:
    local_tests: A dictionary of Model entities in local memory of
    the format {LuciTest.key: LuciTest entity}
  
  Returns:
    The number of disabled test variants that were added to the datastore

  """
  new_disabled_test_variants = 0
  local_test_keys = local_tests.keys()
  local_test_entities = local_tests.values()

  # get_multi returns a list, an element is None if the key wasn't found.
  remote_test_entities = ndb.get_multi(local_test_keys)
  test_pairs = zip(local_test_entities, remote_test_entities)

  updated_tests = []

  for test_pair in test_pairs:
    local_test = test_pair[0]
    remote_test = test_pair[1]

    if not remote_test:
      # newly detected test
      updated_tests.append(local_test)
      new_disabled_test_variants += len(local_test.disabled_variants)

    else:
      # newly disabled variants
      newly_disabled_variants = local_test.disabled_variants.difference(
          remote_test.disabled_variants)
      if newly_disabled_variants:
        remote_test.disabled_variants |= newly_disabled_variants
        updated_tests.append(remote_test)
        new_disabled_test_variants += len(newly_disabled_variants)

  ndb.put_multi(updated_tests)
  return new_disabled_test_variants


def ProcessQueryForDisabledTests():
  rows = _ExecuteQuery()

  # Stores disabled tests from latest test run locally
  local_tests = {}  # {LuciTest.key: LuciTest entity}
  for row in rows:
    _CreateLocalTests(row, local_tests)
  _StoreMultipleLocalTests(local_tests)
  _RemoveNoLongerDisabledTests(local_tests)
