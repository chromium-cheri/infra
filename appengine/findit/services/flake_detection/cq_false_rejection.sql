WITH

  # Stores (issue, patch) with a failed and passed builds (includes false cq rejections).
  # Map (issue, patchset, bucket, builder) to the builds that occurred for them.
  # For each build that's mapped, store the steps for that build.
  # Each row will have a unique combination of
  #  issue,
  #  patchset,
  #  cq_name,
  #  committed,
  #  builds.builder.project,
  #  builds.builder.bucket,
  #  builds.builder.builder
  # Example
  # [
  #  {
  #    "issue": "138133",
  #    "patchset": "2",
  #    "cq_name": "fuchsia/zircon",
  #    "committed": "true",
  #    "luci_project": "fuchsia",
  #    "bucket": "try",
  #    "builder": "zircon-x86-gcc",
  #    "failures": "1",
  #    "successes": "1",
  #    "build_failures": [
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
    ca.patchset,
    LOGICAL_OR(ca.committed) as committed,
    ca.cq_name,
    builds.builder.project as luci_project,
    builds.builder.bucket,
    builds.builder.builder,
    ARRAY_AGG(
      CASE
        WHEN builds.status = 'FAILURE' THEN
          STRUCT(builds.id as id, builds.status as build_status, builds.steps)
        ELSE NULL
      END
      IGNORE NULLS
    ) AS build_failures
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
    builds.builder.project,
    builds.builder.bucket,
    builds.builder.builder
  HAVING
    LOGICAL_OR(builds.status = 'FAILURE')
    AND LOGICAL_OR(builds.status = 'SUCCESS')),

  # A list of flaky steps associated with (issue, patchset, bucket, builder, build_id [of failed build])
  # as well as a number of passing/failing with patch/without patch. Filter results by the steps that
  # have failed (with patch) and passed (without patch).
  # Example
  # {
  #  info from above ...
  #  "step_pass_fail": [
  #    {
  #      "step_name": "unittests ",
  #      "with_patch_fail_num": 1,
  #      "without_patch_pass_num": 1
  #    }
  #  ]
  # }
  flaky_steps AS (
  SELECT
      pf.issue,
      pf.patchset,
      pf.committed,
      pf.cq_name,
      pf.luci_project,
      pf.bucket,
      pf.builder,
      (ARRAY(SELECT AS STRUCT
         result.id as build_id,
         REGEXP_REPLACE(step.name, '[(](with(out)? patch)[)]', '') AS step_name,
         ANY_VALUE(CASE
          WHEN step.name LIKE '%(with patch)%'
          THEN step.name
          ELSE
          NULL
         END) as step_name_with_patch
       FROM
         pf.build_failures result,
         result.steps step
       WHERE
         result.build_status = 'FAILURE'
         AND (step.name LIKE '%(with patch)%'
              OR step.name LIKE '%(without patch)%')
         # Filter out layout tests for now since determining a pass/failure for
         # those tests is a bit tricky.
         AND step.name NOT LIKE '%layout%'
       GROUP BY
         result.id,
         step_name
       HAVING
         LOGICAL_OR(step.name LIKE '%(with patch)%' AND step.status = 'FAILURE')
         AND LOGICAL_OR(step.name LIKE '%(without patch)%' AND step.status = 'SUCCESS'))) as step_map
  FROM
    possible_flakes pf),

  # Use the flaky steps and flaky builds with the test results to find the
  # failures F -> F -> F -> F within the failed build.
  flaky_tests AS (
    SELECT
      fs.issue,
      fs.patchset,
      fs.committed,
      fs.cq_name,
      fs.luci_project,
      fs.bucket,
      fs.builder,
      step.build_id,
      tr.buildbot_info.*,
      step.step_name_with_patch as step_name,
      tr.run.name as test_name,
      FORMAT_TIMESTAMP("%Y-%m-%d %H:%M:%S %Z", tr.start_time) AS attempt_ts,
      'CQ_FALSE_REJECTION' AS flake_type
    FROM flaky_steps fs
    CROSS JOIN UNNEST(fs.step_map) step
    INNER JOIN
      # Get the test results that have a build_id. This is better than just joining directly
      # because empty strings can be filtered out. The other way would be to convert the
      # build_ids to strings and string compare, but that's massively slow. Better to just
      # do this.
      (SELECT *
       FROM `test-results-hrd.events.test_results`
       WHERE
         build_id != ''
         AND ARRAY_LENGTH(run.actual) = 4
         AND 'PASS' NOT IN UNNEST(run.actual)
         AND _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)) tr
      ON
        step.build_id = CAST(tr.build_id AS INT64)
        # Find tests that belong to the step that failed (with patch).
        AND step.step_name_with_patch = tr.step_name)


SELECT * FROM flaky_tests
