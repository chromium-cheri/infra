# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import logging

from gae_libs import appengine_util
from libs import time_util
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import FlakeOccurrence
from services import bigquery_helper

# Path to the query used to detect flaky tests.
PATH_TO_FLAKY_TESTS_QUERY = os.path.realpath(
    os.path.join(__file__, os.path.pardir,
                 'flaky_tests.cq_false_rejection.sql'))

def _StoreFlake(row):
  """Store one row as a flake occurrence."""
  step_name = row['step_name']
  test_name = row['test_name']
  cq_name = row['cq_name']
  flake = Flake.Get(step_name, test_name)
  if not flake:
    flake = Flake.Create(step_name, test_name, cq_name=cq_name)
    flake.put()

  build_id = row['build_id']
  master_name = row['master_name']
  builder_name = row['builder']
  build_number = row['build_number']
  time_happened = row['test_start_msec']
  occurrence = FlakeOccurrence.Get(step_name, test_name, build_id)
  if not occurrence:
    occurrence = FlakeOccurrence.Create(step_name, test_name, build_id,
                                        master_name, builder_name, build_number,
                                        time_happened)
    occurrence.put()


def QueryAndStoreFlakes():
  """Run the flaky test query to fetch flake occurrences."""
  with open(PATH_TO_FLAKY_TESTS_QUERY) as f:
    query = f.read()

  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query)

  if not success:  # pragma: no cover
    logging.error(
        'Failed executing the query in: "%s".' % PATH_TO_FLAKY_TESTS_QUERY)
    return

  logging.info('Fetched %d flake occurrences.', len(rows))

  for row in rows:
    _StoreFlake(row)