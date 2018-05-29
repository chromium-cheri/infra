# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os

from gae_libs import appengine_util
from services import bigquery_helper

from model.flake.detection.flake import Flake
from model.flake.detection.flake import ProjectFromCqName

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
