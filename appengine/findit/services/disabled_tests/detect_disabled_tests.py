# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import logging
import os
import re

from google.appengine.ext import ndb

from gae_libs import appengine_util
from libs import time_util
from model.flake.flake import Flake
from model.test_inventory import LuciTest
from services import bigquery_helper
from services import step_util

_DEFAULT_LUCI_PROJECT = 'chromium'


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


def GetMSanStatus(builder_name):
  MSan = re.search('(MSan)', builder_name, re.I)
  if MSan:
    return True
  else:
    return False


def _CreateDisabledVariant(build_id, builder_name, step_name):
  """Adds a variant for which a test is disabled to a local LuciTest entity.

  Args:
    builder_name: used to identify the configurations for which the test is
      disabled

  """
  os_configuration = 'os:%s' % step_util.GetPlatform(build_id, builder_name,
                                                     step_name)
  MSan_configuration = 'MSan:%s' % GetMSanStatus(builder_name)
  return (os_configuration, MSan_configuration)


def _CreateLocalTests(row, local_tests, query_time):
  """Creates a LuciTest entity for a row fetched from BigQuery."""
  build_id = row['build_id']
  builder_name = row['builder_name']
  step_name = row['step_name']
  test_name = row['test_name']
  normalized_step_name = Flake.NormalizeStepName(build_id, step_name)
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
        last_updated_time=query_time)
    local_tests[test_key] = test

  # Add disabled variant to local disabled test
  disabled_variant = _CreateDisabledVariant(build_id, builder_name, step_name)
  local_tests[test_key].disabled_test_variants.add(disabled_variant)
  return test


@ndb.transactional
def _UpdateDatastore(test_key, disabled_test_variants, query_time):
  test = test_key.get()
  if not test:
    test = LuciTest(key=test_key)
  test.disabled_test_variants = disabled_test_variants
  test.last_updated_time = query_time
  test.put()


def _UpdateCurrentlyDisabledTests(local_tests):
  """Stores currently disabled tests.

  Args:
    local_tests: A dictionary of LuciTest entities in local memory of
    the format {LuciTest.key: LuciTest entity}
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


def _UpdateNoLongerDisabledTests(local_tests, query_time):
  """Removes test variants from LuciTest entities which are no longer disabled.

  Args:
    local_tests: A dictionary of LuciTest entities in local memory of
    the format {LuciTest.key: LuciTest entity}
  """
  disabled_test_keys = LuciTest.query(LuciTest.disabled == True).fetch(
      keys_only=True)

  # local_test.keys has currently disabled test keys
  no_longer_disabled_test_keys = set(disabled_test_keys) - set(
      local_tests.keys())

  for no_longer_disabled_test_key in no_longer_disabled_test_keys:
    _UpdateDatastore(no_longer_disabled_test_key, set(), query_time)


def ProcessQueryForDisabledTests():
  rows = _ExecuteQuery()
  query_time = time_util.GetUTCNow()

  # Stores disabled tests from latest test run locally
  local_tests = {}  # {LuciTest.key: LuciTest entity}
  for row in rows:
    _CreateLocalTests(row, local_tests, query_time)
  _UpdateCurrentlyDisabledTests(local_tests)
  _UpdateNoLongerDisabledTests(local_tests, query_time)
