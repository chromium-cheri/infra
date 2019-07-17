# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
from datetime import datetime
import os
import re

from google.appengine.api import memcache
from google.appengine.ext import ndb

from common.swarmbucket import swarmbucket
from gae_libs import appengine_util
from libs import time_util
from model.flake.flake import Flake
from model.test_inventory import LuciTest
from services import bigquery_helper

_DEFAULT_LUCI_PROJECT = 'chromium'
_LUCI_CHROMIUM_CI_BUCKET = 'luci.chromium.ci'
_LUCI_CHROMIUM_TRY_BUCKET = 'luci.chromium.try'
_OS_CONFIGURATION_PATTERN = re.compile(r'^[os]')


def _GetLastDisabledTestQueryTimeCacheKey(namespace):
  return '{}-{}'.format(namespace, 'last_disabled_test_query_time')


def _CacheLastDisabledTestQueryTime(last_disabled_test_query_time,
                                    namespace='chromium/src'):
  """Saves last_disabled_test_query_time to memcache.

  Once cached, the value will never expires until next time this function is
  called.
  """
  if not last_disabled_test_query_time or not isinstance(
      last_disabled_test_query_time, datetime):
    return
  memcache.set(
      key=_GetLastDisabledTestQueryTimeCacheKey(namespace),
      value=last_disabled_test_query_time)


def _GetLastDisabledTestQueryTime(namespace='chromium/src'):
  return memcache.get(_GetLastDisabledTestQueryTimeCacheKey(namespace))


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


def _IdentifyTestPlatform(builder_name):
  """Identifies platform of a test variant based on builder_name."""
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

  logging.error('Failed to identify platform for this test variant.')
  return None


def _AddDisabledVariant(test, builder_name):
  """Adds a variant for which a test is disabled to a local LuciTest entity.

  Args:
    builder_name: used to identify the configurations for which the test is
      disabled

  """
  disabled_os_configuration = _IdentifyTestPlatform(builder_name)
  disabled_variant = (disabled_os_configuration,)
  test.disabled_test_variants.add(disabled_variant)


def _UpdateNoLongerDisabledTests(local_tests):
  """Removes test variants from LuciTest entities which are no longer disabled.

  Args:
    local_tests: A dictionary of LuciTest entities in local memory of
    the format {LuciTest.key: LuciTest entity}
  """
  disabled_test_query = LuciTest.query().filter(
      ndb.AND(LuciTest.disabled == True,
              LuciTest.last_updated_time < _GetLastDisabledTestQueryTime()))
  max_batch_size = 1000
  cursor = None
  more = True

  while more:

    remote_tests, cursor, more = disabled_test_query.fetch_page(
        max_batch_size, start_cursor=cursor)

    updated_tests = []

    for remote_test in remote_tests:
      if remote_test.key not in local_tests:
        # Remove no longer disabled variants.
        remote_test.disabled_test_variants = set()
        remote_test.last_updated_time = _GetLastDisabledTestQueryTime()
        updated_tests.append(remote_test)

    if updated_tests:
      ndb.put_multi(updated_tests)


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

  test_key = LuciTest.CreateKey(_DEFAULT_LUCI_PROJECT, normalized_step_name,
                                normalized_test_name)

  # Checks if already exists in local_tests, otherwise creates new enity.
  if test_key in local_tests:
    #newly detected test variants
    test = local_tests[test_key]
  else:
    #newly detected test
    test = LuciTest(
        key=test_key,
        disabled_test_variants=set(),
        last_updated_time=_GetLastDisabledTestQueryTime())
    local_tests[test_key] = test

  # Add disabled variant to local disabled test
  _AddDisabledVariant(local_tests[test_key], builder_name)
  return test


def _StoreMultipleLocalTests(local_tests):
  """Stores multiple LuciTest entities.

  Args:
    local_tests: A dictionary of Model entities in local memory of
    the format {LuciTest.key: LuciTest entity}
  """
  ndb.put_multi(local_tests.values())


def ProcessQueryForDisabledTests():
  rows = _ExecuteQuery()
  _CacheLastDisabledTestQueryTime(time_util.GetUTCNow())

  # Stores disabled tests from latest test run locally
  local_tests = {}  # {LuciTest.key: LuciTest entity}
  for row in rows:
    _CreateLocalTests(row, local_tests)
  _StoreMultipleLocalTests(local_tests)
  _UpdateNoLongerDisabledTests(local_tests)
