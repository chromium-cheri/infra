# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os

from gae_libs import appengine_util
from services import bigquery_helper

from model.flake.detection.flake import Flake
from model.flake.detection.flake import ProjectFromCqName
from model.flake.detection.flake_occurrence import CqFalseRejectionFlakeOccurrence

# Path to the query used to detect flaky tests.
PATH_TO_FLAKY_TESTS_QUERY = os.path.realpath(
    os.path.join(__file__, os.path.pardir,
                 'flaky_tests.cq_false_rejection.sql'))


def _StoreFlake(row):
  """Store one row as a flake occurrence."""
  project = ProjectFromCqName(row['cq_name'])
  step_name = row['step_name']
  test_name = row['test_name']
  flake = Flake.Get(project, step_name, test_name)
  if not flake:
    flake = Flake.Create(project, step_name, test_name)
    flake.put()

  build_id = row['build_id']
  master_name = row['master_name']
  builder_name = row['builder']
  view_url = row['view_url']
  reference_succeeded_build_view_url = row['reference_succeeded_build_view_url']
  time_happened = row['test_start_msec']
  flake_occurrence = CqFalseRejectionFlakeOccurrence.Get(project, step_name, test_name, build_id)
  if not flake_occurrence:
    flake_occurrence = CqFalseRejectionFlakeOccurrence.Create(
      project=project,
      step_name=step_name,
      test_name=test_name,
      build_id=build_id,
      master_name=master_name,
      builder_name=builder_name,
      view_url=view_url,
      reference_succeeded_build_view_url=reference_succeeded_build_view_url,
      time_happened=time_happened)
    flake_occurrence.put()


def QueryAndStoreFlakes():
  """Runs the query to fetch flakes occurences that caused false rejections."""
  with open(PATH_TO_FLAKY_TESTS_QUERY) as f:
    query = f.read()

  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query)

  if not success:
    logging.error('Failed executing the query to detect flakes.')
    return

  logging.info('Fetched %d flake occurences.', len(rows))
  for row in rows:
    _StoreFlake(row)
