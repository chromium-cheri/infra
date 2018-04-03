# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from gae_libs import appengine_util
from libs import time_util
from model.flake.detection import flake_occurrence
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import FlakeOccurrence
from model.flake.detection.flake_occurrence import FlakeType
from services import bigquery_helper
from services.flake_detection import detection_filing_util

# Query for CQ flakes.
_CQ_FLAKES_QUERY = ("""
WITH

  # Map the commit queue builds to the status of each build. The case
  # we're after is Both a passing and failing build on the same
  # master/builder for the same issue/patchset.
  flaky_builds AS (
  SELECT
    ca.issue,
    ca.patchset,
    ca.cq_name,
    ca.committed,
    builds.builder.project as luci_project,
    builds.builder.bucket as bucket,
    builds.builder.builder as builder,
    ARRAY_AGG(STRUCT(id, builds.status as build_status, steps as step)) AS steps,
    COUNTIF(builds.status = 'SUCCESS') AS successes,
    COUNTIF(builds.status = 'FAILURE') AS failures
  FROM
    `chrome-infra-events.aggregated.cq_attempts` ca
  CROSS JOIN
    UNNEST(ca.contributing_bbucket_ids) as build_id
  INNER JOIN
    (`cr-buildbucket.builds.completed_BETA` builds
      CROSS JOIN builds.steps)
  ON
    build_id = builds.id
  WHERE
    builds.create_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)
  GROUP BY
    issue,
    patchset,
    cq_name,
    committed,
    builds.builder.project,
    builds.builder.bucket,
    builds.builder.builder
  HAVING
    successes > 0
    AND failures > 0),

  # For each of the flaky builds, get the steps and their result. We're eventually
  # interested in the (with patch) passing and (without patch) failing.
  steps_in_flaky_builds AS (
  SELECT
    fb.issue,
    fb.patchset,
    fb.cq_name,
    fb.committed,
    fb.luci_project,
    fb.bucket,
    fb.builder,
    step.id as build_id,
    REGEXP_REPLACE(step.step.name, '[(](with(out)? patch|retry summary)[)]', '') AS normalized_step_name,
    COUNTIF(step.step.name like '%(without patch)%' and step.step.status = 'SUCCESS') as without_patch_pass_num,
    COUNTIF(step.step.name like '%(with patch)%' and step.step.status = 'FAILURE') as with_patch_failure_num
  FROM
    flaky_builds fb
  CROSS JOIN
    UNNEST(fb.steps) AS step
  GROUP BY
    fb.issue,
    fb.patchset,
    fb.cq_name,
    fb.committed,
    fb.luci_project,
    fb.bucket,
    fb.builder,
    step.id,
    normalized_step_name
  HAVING
    without_patch_pass_num > 0
    AND with_patch_failure_num > 0),

  # Get the test results that have a build_id.
  tr AS (
  SELECT *
  FROM `test-results-hrd.events.test_results` tr
  WHERE
    tr.build_id != ''
    AND _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)),

  # Use the flaky steps and flaky builds with the test results to find the
  # failures F -> F -> F -> F within the failed build.
  flaky_tests AS (
  SELECT
    sifb.*,
    tr.buildbot_info.*,
    tr.path as test_name,
    FORMAT_TIMESTAMP("%Y-%m-%d %H:%M:%S %Z", tr.start_time) as attempt_ts
  FROM
    steps_in_flaky_builds sifb
  INNER JOIN
    tr
  ON
    CAST(tr.build_id AS INT64) = sifb.build_id
  WHERE
    ARRAY_LENGTH(tr.run.actual) = 4
    AND tr.run.actual[ORDINAL(4)] != 'PASS')

# Actual schema that will be delivered to app.
SELECT
 ft.attempt_ts as attempt_ts,
 ft.issue AS issue,
 ft.patchset AS patchset,
 ft.cq_name AS cq_name,
 ft.luci_project AS luci_project,
 ft.committed AS committed,
 ft.build_id as build_id,
 ft.master_name AS master_name,
 ft.builder_name AS builder_name,
 ft.build_number AS build_number,
 ft.normalized_step_name AS step_name,
 ft.test_name AS test_name,
 "CQ_FALSE_REJECTION" as flake_type
FROM flaky_tests ft
""")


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
  timestamp = time_util.DatetimeFromString(
      row['attempt_ts'])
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
  occurrence = FlakeOccurrence.Get(step_name, test_name, build_id)
  if not occurrence:
    occurrence = FlakeOccurrence.Create(step_name, test_name, build_id,
                                        master_name, builder_name, build_number,
                                        time_util.GetUTCNow(), flake_type)
    occurrence.put()

  return True, flake


def QueryAndStoreFlakes():
  """Run a query to fetch flake occurrences and kick off issue filing."""
  # Fetch rows.
  # TODO(crbug.com/825992): Store row in structured object.
  success, rows = bigquery_helper.ExecuteQuery(
      appengine_util.GetApplicationId(), _CQ_FLAKES_QUERY)
  if not success:  # pragma: no cover
    logging.error('CQ flakes query failed, check logs for debugging.')
    return

  logging.info('Found a total of %d flake occurrences.', len(rows))

  # Iterate through the query results and store them. Keep track of the changed
  # parent Flakes and kick off a job for each of them.
  changed_flakes = []
  for row in rows:
    success, parent = _StoreFlake(row)

    if success:
      changed_flakes.append(parent)

  logging.info('Total of %d parent flakes were affected.', len(changed_flakes))

  # For each of the changed flakes, check for bugs to be filed.
  for flake in changed_flakes:
    detection_filing_util.CheckAndFileBugForDetectedFlake(flake)
