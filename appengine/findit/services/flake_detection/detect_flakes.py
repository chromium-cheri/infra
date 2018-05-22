# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os

import logging

from gae_libs import appengine_util
from libs import time_util
from model.flake.detection import flake_occurrence
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import FlakeOccurrence
from model.flake.detection.flake_occurrence import FlakeType
from services import bigquery_helper
from services.flake_detection import detection_filing_util

# Path to the query used to detect flaky tests.
PATH_TO_FLAKY_TESTS_QUERY = os.path.realpath(
  os.path.join(__file__, os.path.pardir, 'flaky_tests.cq_false_rejection.sql'))

def MonorailProjectForCqName(cq_name):
  """Given a cq_name, return the monorail project."""
  if 'v8' in cq_name:
    return 'v8'
  elif 'webrtc' in cq_name:
    return 'webrtc'
  else:
    return 'chromium'


def _StoreFlake(row):
  """Store one row as a flake occurrence."""
  # Schema:
  # attempt_ts (str)
  # test_name (str)
  # step_name (str)
  # master_name (str)
  # builder_name (str)
  # build_number (int)
  # build_id (int)
  # flake_type (str)
  # cq_name (str)
  timestamp = time_util.DatetimeFromString(row['attempt_ts'])
  test_name = row['test_name']
  step_name = row['step_name']
  master_name = row['master_name']
  builder_name = row['builder_name']
  build_number = row['build_number']
  build_id = row['build_id']
  flake_type = flake_occurrence.FlakeTypeFromString(row['flake_type'])
  cq_name = row['cq_name']
  luci_project = row['luci_project']

  if (not timestamp or not test_name or not step_name or not master_name or
      not builder_name or not build_number or not build_id or not flake_type or
      not cq_name or not luci_project):
    return False, None

  # Get or create the parent flake.
  flake = Flake.Get(step_name, test_name)
  if not flake:
    flake = Flake.Create(
        step_name, test_name, project_id=MonorailProjectForCqName(cq_name))
    flake.put()

  # Get or create the flake occurrence.

  # TODO there is a bug, if occurence is already there, then we shouldn't add
  # that flake to the changed list.
  occurrence = FlakeOccurrence.Get(step_name, test_name, build_id)
  if not occurrence:
    occurrence = FlakeOccurrence.Create(step_name, test_name, build_id,
                                        master_name, builder_name, build_number,
                                        time_util.GetUTCNow(), flake_type)
    occurrence.put()

  return True, flake


def QueryAndStoreFlakes():
  """Run the flaky test query to fetch flake occurrences."""
  with open(PATH_TO_FLAKY_TESTS_QUERY) as f:
    query = f.read()

  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), query)

  if not success:  # pragma: no cover
    logging.error('Failed executing the query in: "%s".' % PATH_TO_FLAKY_TESTS_QUERY)
    return

  logging.info('Fetched %d flake occurrences.', len(rows))

  for row in rows:
    success, parent = _StoreFlake(row)

    if success:
      changed_flakes.append(parent)

  logging.info('Total of %d parent flakes were affected.', len(changed_flakes))