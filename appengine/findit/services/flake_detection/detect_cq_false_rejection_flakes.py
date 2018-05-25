# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os

from gae_libs import appengine_util
from services import bigquery_helper

# Path to the query used to detect flaky tests.
PATH_TO_FLAKY_TESTS_QUERY = os.path.realpath(
    os.path.join(__file__, os.path.pardir,
                 'flaky_tests.cq_false_rejection.sql'))


def _StoreFlake(row):
  """Store one row as a flake occurrence."""
  print 'what'

def QueryAndStoreFlakes():
  """Runs the query to fetch flakes occurences that caused false rejections."""
  with open(PATH_TO_FLAKY_TESTS_QUERY) as f:
    query = f.read()

  # TODO: add comment to explain 120 seconds, please continue tuen this parameter.
  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query, timeout=120000)

  if not success:
    logging.error('Failed executing the query to detect flakes.')
    return

  logging.info('Fetched %d flake occurences.', len(rows))
  for row in rows:
    _StoreFlake(row)