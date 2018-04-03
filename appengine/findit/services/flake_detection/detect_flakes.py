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

  # Map each patch to build ids. Each row will have one build
  # id for the given issue/patchset. Unique issue/patchset/build_id.
  patch_to_builds AS (
  SELECT
    issue,
    patchset,
    build_id,
    cq_name,
    ca.committed,
    timestamp_millis(first_start_msec) as start_ts
  FROM
    `chrome-infra-events.aggregated.cq_attempts` ca,
    ca.contributing_bbucket_ids AS build_id),

  # Map the commit queue builds to the status of each build. The case
  # we're after is Both a passing and failing build on the same
  # master/builder for the same issue/patchset.
  flaky_builds AS (
  SELECT
    ptb.issue,
    ptb.patchset,
    ANY_VALUE(builds.builder.project) as luci_project,
    builds.builder.bucket as bucket,
    builds.builder.builder as builder,
    ARRAY_AGG(STRUCT(id, builds.status as build_status, steps as step)) AS steps,
    COUNTIF(builds.status = 'SUCCESS') AS successes,
    COUNTIF(builds.status = 'FAILURE') AS failures
  FROM
    patch_to_builds ptb
  INNER JOIN
    (`cr-buildbucket.builds.completed_BETA` builds
      CROSS JOIN builds.steps)
  ON
    ptb.build_id = builds.id
  WHERE
    builds.create_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)
  GROUP BY
    issue,
    patchset,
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
    fb.luci_project,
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
    fb.luci_project,
    fb.bucket,
    fb.builder,
    step.id,
    normalized_step_name
  HAVING
    without_patch_pass_num > 0
    AND with_patch_failure_num > 0),

  # Get the test results that have a build_id.
  tr as (
  select *
  from `test-results-hrd.events.test_results` tr
  where
    tr.build_id != ''
    and _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)),

  # Use the flaky steps and flaky builds with the test results to find the
  # failures F -> F -> F -> F within the failed build.
  flaky_tests as (
  SELECT
    sifb.build_id,
    sifb.issue,
    sifb.patchset,
    sifb.luci_project,
    tr.buildbot_info.*,
    sifb.normalized_step_name,
    tr.path as test_name,
    tr.run.actual
  FROM
    steps_in_flaky_builds sifb
  INNER JOIN
    tr
  ON
    CAST(tr.build_id as INT64) = sifb.build_id
  WHERE
    array_length(tr.run.actual) = 4
    and tr.run.actual[ordinal(array_length(tr.run.actual))] != 'PASS'
    )

# Actual schema that will be delivered to app.
select
 ANY_VALUE(FORMAT_TIMESTAMP("%Y-%m-%d %H:%M:%S %Z", ptb.start_ts, "UTC")) as attempt_ts,
 ft.issue,
 ft.patchset,
 ANY_VALUE(ptb.cq_name) as cq_name,
 ANY_VALUE(ptb.committed) as committed,
 ANY_VALUE(ft.luci_project) as luci_project,
 ANY_VALUE(ft.build_id) as build_id,
 ft.master_name as master_name,
 ft.builder_name as builder_name,
 ANY_VALUE(ft.build_number) as build_number,
 ft.normalized_step_name as step_name,
 ft.test_name
from flaky_tests ft
inner join patch_to_builds ptb
on ft.build_id = ptb.build_id
group by
  ft.issue,
  ft.patchset,
  ft.master_name,
  ft.builder_name,
  ft.normalized_step_name,
  ft.test_name
order by
  step_name, test_name
-- select * from steps_in_flaky_builds limit 1000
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
      row['attempt_ts']) if 'attempt_ts' in row else None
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
