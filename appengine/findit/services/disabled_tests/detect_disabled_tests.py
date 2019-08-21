# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import re

from google.appengine.ext import ndb

from common.swarmbucket import swarmbucket
from gae_libs import appengine_util
from libs import time_util
from model.flake.flake import Flake
from model.test_inventory import LuciTest
from services import bigquery_helper
from services import step_util

_DEFAULT_LUCI_PROJECT = 'chromium'

_MEMORY_FLAGS_REGEX = {
    re.compile('(ASan)', re.I): 'ASan:True',
    re.compile('(LSan)', re.I): 'LSan:True',
    re.compile('(MSan)', re.I): 'MSan:True',
    re.compile('(TSan)', re.I): 'TSan:True',
    re.compile('(UBSan)', re.I): 'UBSan:True',
}

_LUCI_CHROMIUM_CI = swarmbucket.GetMasters("luci.chromium.ci")
_LUCI_CHROMIUM_TRY = swarmbucket.GetMasters("luci.chromium.try")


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

  logging.info('Fetched %d rows for disabled tests from BigQuery.', len(rows))
  return rows


def _GetMemoryFlags(builder_name):
  """Parses the builder_name for memory flags."""
  memory_flags = []
  for memory_flag_pattern in _MEMORY_FLAGS_REGEX.keys():
    if re.search(memory_flag_pattern, builder_name):
      memory_flags.append(_MEMORY_FLAGS_REGEX[memory_flag_pattern])
  return memory_flags


def _CreateDisabledVariant(build_id, builder_name, step_name):
  """Creates a test variant for which a test is disabled.

  Args:
    build_id(int): Build id of the build.
    builder_name(str): Builder name of the build.
    step_name(str): The name of the step.
  
  Returns:
    variant_configurations(tuple): Alphabetically sorted tuple of key-value
      pairs defining the test variant.
  """
  variant_configurations = []
  platform = step_util.GetPlatform(build_id, builder_name, step_name)
  if platform:
    variant_configurations.append('os:%s' % platform)
  else:
    logging.info('Failed to obtain platform for build_id: %s', build_id)
    return

  variant_configurations.extend(_GetMemoryFlags(builder_name))
  variant_configurations.sort()
  return tuple(variant_configurations)


def _CreateLocalTests(row, local_tests, query_time):
  """Creates a LuciTest entity for a row fetched from BigQuery.

  Args:
    row: A row of query result.
    local_tests(dict): LuciTest entities in local memory in the format
      {LuciTest.key: LuciTest entity}
    query_time(datetime): The time of the latest query.
  """
  build_id = row['build_id']
  builder_name = row['builder_name']
  step_name = row['step_name']
  test_name = row['test_name']
  normalized_step_name = Flake.NormalizeStepName(build_id, step_name)
  normalized_test_name = Flake.NormalizeTestName(test_name, step_name)

  test_key = LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, normalized_step_name,
                                normalized_test_name)

  disabled_variant = _CreateDisabledVariant(build_id, builder_name, step_name)
  if not disabled_variant:
    return None

  # Checks if already exists in local_tests, otherwise creates new enity.
  if test_key in local_tests:
    #newly detected test variants
    test = local_tests[test_key]
  else:
    #newly detected test
    test = LuciTest(
        key=test_key,
        disabled_test_variants=set(),
        last_updated_time=query_time)
    local_tests[test_key] = test

  local_tests[test_key].disabled_test_variants.add(disabled_variant)


@ndb.transactional
def _UpdateDatastore(test_key, disabled_test_variants, query_time):
  """Updates disabled_test_variants for a LuciTest in the datastore.

  Args:
    test_key(ndb.Key): Key of LuciTest entities.
    disabled_test_variants(set): Disabled test variants to write to datastore.
    query_time(datetime): The time of the latest query.
  """
  test = test_key.get()
  if not test:
    test = LuciTest(key=test_key)
  test.disabled_test_variants = disabled_test_variants
  test.last_updated_time = query_time
  test.put()


def _UpdateCurrentlyDisabledTests(local_tests):
  """Stores currently disabled tests.

  Args:
    local_tests(dict): LuciTest entities in local memory in the format
      {LuciTest.key: LuciTest entity}
  """
  remote_tests = ndb.get_multi(local_tests.keys())
  test_pairs = zip(remote_tests, local_tests.values())

  updated_tests = []

  for test_pair in test_pairs:
    remote_test, local_test = test_pair
    # test not in datastore
    if not remote_test:
      updated_tests.append(local_test)
    # test variants changed
    elif local_test.disabled_test_variants.symmetric_difference(
        remote_test.disabled_test_variants):
      updated_tests.append(local_test)

  for updated_test in updated_tests:
    _UpdateDatastore(updated_test.key, updated_test.disabled_test_variants,
                     updated_test.last_updated_time)


def _UpdateNoLongerDisabledTests(currently_disabled_test_keys, query_time):
  """Removes test variants from LuciTest entities which are no longer disabled.

  Args:
    currently_disabled_test_keys(list): Keys of currently disabled LuciTest
      entities.
    query_time(datetime): The time of the latest query.
  """
  # pylint: disable=singleton-comparison
  disabled_test_keys = LuciTest.query(LuciTest.disabled == True).fetch(
      keys_only=True)

  no_longer_disabled_test_keys = set(disabled_test_keys) - set(
      currently_disabled_test_keys)

  for no_longer_disabled_test_key in no_longer_disabled_test_keys:
    _UpdateDatastore(no_longer_disabled_test_key, set(), query_time)


def ProcessQueryForDisabledTests():
  parameters = [
      bigquery_helper.GenerateArrayQueryParameter(
          'supported_masters', 'STRING', _LUCI_CHROMIUM_CI + _LUCI_CHROMIUM_TRY)
  ]
  rows = _ExecuteQuery(parameters=parameters)
  query_time = time_util.GetUTCNow()

  # Stores disabled tests from latest test run locally
  local_tests = {}  # {LuciTest.key: LuciTest entity}
  for row in rows:
    _CreateLocalTests(row, local_tests, query_time)
  _UpdateCurrentlyDisabledTests(local_tests)
  _UpdateNoLongerDisabledTests(local_tests.keys(), query_time)
