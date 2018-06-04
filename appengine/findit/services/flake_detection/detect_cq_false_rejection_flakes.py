# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os

from gae_libs import appengine_util
from services import bigquery_helper

from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import CQFalseRejectionFlakeOccurrence

# Path to the query used to detect flaky tests.
PATH_TO_FLAKY_TESTS_QUERY = os.path.realpath(
    os.path.join(__file__, os.path.pardir,
                 'flaky_tests.cq_false_rejection.sql'))


def _StoreFlake(row):
  """Store one row as a flake occurrence."""
  luci_project = row['luci_project']
  step_name = row['step_name']
  test_type = row['test_type']
  test_name = row['test_name']

  flake = Flake.Get(
      luci_project=luci_project, step_name=step_name, test_name=test_name)
  if not flake:
    flake = Flake.Create(
        luci_project=luci_project,
        step_name=step_name,
        test_name=test_name,
        test_type=test_type)
    flake.put()

  build_id = row['build_id']
  luci_bucket = row['luci_bucket']
  luci_builder = row['luci_builder']
  legacy_master_name = row['legacy_master_name']
  reference_succeeded_build_id = row['reference_succeeded_build_id']
  time_happened = row['test_start_msec']

  flake_occurrence = CQFalseRejectionFlakeOccurrence.get_by_id(
      build_id, parent=flake.key)
  is_new_occurrence = False
  if not flake_occurrence:
    flake_occurrence = CQFalseRejectionFlakeOccurrence.Create(
        build_id=build_id,
        luci_project=luci_project,
        luci_bucket=luci_bucket,
        luci_builder=luci_builder,
        legacy_master_name=legacy_master_name,
        reference_succeeded_build_id=reference_succeeded_build_id,
        time_happened=time_happened,
        parent_flake_key=flake.key)
    flake_occurrence.put()
    is_new_occurrence = True

  return flake_occurrence, is_new_occurrence


def QueryAndStoreFlakes():
  """Runs the query to fetch flakes occurrences that caused false rejections."""
  with open(PATH_TO_FLAKY_TESTS_QUERY) as f:
    query = f.read()

  query += ' LIMIT 2'

  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query)

  if not success:
    logging.error('Failed executing the query to detect flakes.')
    return

  logging.info('Fetched %d flake occurences.', len(rows))
  new_flake_occurrences = []
  for row in rows:
    flake_occurrence, is_new_occurrence = _StoreFlake(row)
    if is_new_occurrence:
      new_flake_occurrences.append(flake_occurrence)

  return new_flake_occurrences