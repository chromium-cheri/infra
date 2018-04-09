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

  # Stores (issue, patch) with a failed and passed builds
  # (includes false cq rejections). Map (issue, patchset, bucket, builder) to
  # the builds that occurred for them. For each build that's mapped, store the
  # steps for that build. Each row will have a unique combination of:
  #  issue,
  #  patchset,
  #  cq_name,
  #  committed,
  #  builds.builder.project,
  #  builds.builder.bucket,
  #  builds.builder.builder
  # -----------------------
  # Example
  # [
  #  {
  #    "issue": "138133",
  #    "cq_name": "fuchsia/zircon",
  #    "patchset": "2",
  #    "committed": "true",
  #    "bucket": "try",
  #    "builder": "zircon-x86-gcc",
  #    "luci_project": "fuchsia",
  #    "failures": "1",
  #    "successes": "1",
  #    "results": [
  #      {
  #        "id": "8950685706099464064",
  #        "build_status": "FAILURE",
  #        "steps": [ .. ]
  #      },
  #      {
  #        "id": "8950684888673164560",
  #        "build_status": "SUCCESS",
  #        "steps": [ ... ]
  #      }
  #    ]
  #  }
  # ]
  possible_flakes AS (
  SELECT
    ca.issue,
    ca.cq_name,
    ca.patchset,
    ca.committed,
    builds.builder.bucket as bucket,
    builds.builder.builder as builder,
    builds.builder.project as luci_project,
    COUNTIF(builds.status = 'FAILURE') AS failures,
    COUNTIF(builds.status = 'SUCCESS') AS successes,
    ARRAY_AGG(STRUCT(id,
                     builds.status as build_status,
                     builds.steps as steps)) AS results
  FROM
    `chrome-infra-events.aggregated.cq_attempts` ca
  CROSS JOIN
    UNNEST(ca.contributing_bbucket_ids) as build_id
  INNER JOIN
    `cr-buildbucket.builds.completed_BETA` builds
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

  # A list of flaky steps associated with
  # (issue, patchset, bucket, builder, build_id [of failed build])
  # as well as a count of with_patch_pass and without_patch_fail.
  # Example
  # {
  #  "issue": "992999",
  #  "bucket": "try",
  #  "cq_name": "chromium/chromium/src",
  #  "builder": "linux_chromium_rel_ng",
  #  "patchset": "2",
  #  "committed": "false",
  #  "build_id": "8950238643325960688",
  #  "step_pass_fail": [
  #    {
  #      "step_name": "site_per_process_webkit_layout_tests ",
  #      "with_patch_pass_num": "2",
  #      "without_patch_failure_num": "1"
  #    },
  #    {
  #      "step_name": "webkit_layout_tests ",
  #      "with_patch_pass_num": "1",
  #      "without_patch_failure_num": "1"
  #    }
  #  ]
  # }
  flaky_steps AS (
  SELECT
      pf.issue,
      pf.bucket,
      pf.cq_name,
      pf.builder,
      pf.patchset,
      pf.committed,
      pf.luci_project,
      (SELECT
         ANY_VALUE(result.id) as build_id
       FROM
         pf.results result
       WHERE
         result.build_status = 'FAILURE') as build_id,
      (ARRAY(SELECT AS STRUCT
         REGEXP_REPLACE(step.name,
                        '[(](with(out)? patch|retry summary)[)]',
                        '') AS step_name,
         COUNTIF(
            step.name like '%(with patch)%' and
            step.status = 'SUCCESS') as with_patch_pass_num,
         COUNTIF(
            step.name like '%(without patch)%' and
            step.status = 'FAILURE') as without_patch_failure_num
       FROM
         pf.results result,
         result.steps step
       WHERE result.build_status = 'FAILURE'
       GROUP BY
        step_name
       HAVING
        with_patch_pass_num > 0
        AND without_patch_failure_num > 0)) as step_map
  FROM
    possible_flakes pf),

  # Get the test results that have a build_id. This is better than just joining
  # directly because empty strings can be filtered out. The other way would be
  # to convert the build_ids to strings and string compare, but that's massively
  # slow. Better to just do this.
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
    fs.issue,
    fs.cq_name,
    fs.patchset,
    fs.committed,
    fs.build_id,
    fs.luci_project,
    step.step_name,
    tr.buildbot_info.master_name,
    tr.buildbot_info.builder_name,
    tr.buildbot_info.build_number,
    ARRAY_AGG(
      STRUCT(tr.path as test_name,
        FORMAT_TIMESTAMP("%Y-%m-%d %H:%M:%S %Z", tr.start_time) as attempt_ts,
        run.actual as results)) as failed_tests
  FROM
    flaky_steps fs
  CROSS JOIN
    UNNEST(fs.step_map) step
  INNER JOIN
    tr
  ON
    CAST(tr.build_id AS INT64) = fs.build_id
  WHERE
    ARRAY_LENGTH(tr.run.actual) = 4
    AND tr.run.actual[ORDINAL(4)] not like '%PASS%'
  GROUP BY
    issue,
    cq_name,
    patchset,
    committed,
    build_id,
    step_name,
    bucket,
    builder,
    luci_project,
    tr.buildbot_info.master_name,
    tr.buildbot_info.builder_name,
    tr.buildbot_info.build_number)


# Actual schema that will be delivered to app.
SELECT
 ft.issue AS issue,
 ft.patchset AS patchset,
 ft.cq_name AS cq_name,
 ft.committed AS committed,
 ft.luci_project AS luci_project,
 ft.build_id as build_id,
 ft.step_name AS step_name,
 ft.master_name AS master_name,
 ft.builder_name AS builder_name,
 ft.build_number AS build_number,
 failed_test.test_name AS test_name,
 "CQ_FALSE_REJECTION" as flake_type,
 failed_test.attempt_ts as attempt_ts
FROM
  flaky_tests ft
CROSS JOIN
  ft.failed_tests as failed_test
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
