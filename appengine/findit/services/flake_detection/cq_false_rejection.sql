  # This query is used by Findit to detect flaky tests on CQ.
  # Contact: chrome-findit@
  #
  # Note: WebKit layout tests are supported, but might need furthur tuning.
WITH
  # patchset_groups is to build up:
  # 1. the equivalent patchset groups with their metadata (cq name, group id, committed, etc)
  # 2. the group of builds within that equivalent patchset group
  patchset_groups AS (
  SELECT
    ca.cq_name,
    ca.issue,
    # Use the earliest_equivalent_patchset as group id, because more new equivalent patchsets could be created.
    (CASE
        WHEN ca.earliest_equivalent_patchset > 0 THEN CAST(ca.earliest_equivalent_patchset AS STRING) # Integer type. This field was added on April 5, 2018.
        ELSE ca.patchset  # String type.
      END) AS patchset_group_id,
    # ca.patchset AS patchset_group_id,  # Uncomment and replace the above to disable the equivalent patchset concept.
    # If the latest patchset is committed, other patchsets in the same group are considered as effectively committed.
    LOGICAL_OR(ca.committed) AS committed,
    # CQ will reuse successful builds from an early equivalent patchset, thus dedup is needed here.
    ARRAY_AGG(DISTINCT build_id) build_ids
  FROM
    `chrome-infra-events.aggregated.cq_attempts` ca,
    ca.contributing_bbucket_ids build_id
  WHERE
    1 = 1
    #AND TIMESTAMP_MILLIS(CAST(ca.attempt_start_msec AS INT64)) >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)
    AND ca.cq_name = 'chromium/chromium/src'  # To test on Chromium CQ only.
    #AND ca.issue = '1000137'  # To test the query against one CL.
    #AND TIMESTAMP('2018-04-06') <= TIMESTAMP_MILLIS(CAST(ca.attempt_start_msec AS INT64)) # to Test the query at a time range.
  GROUP BY
    ca.cq_name,
    ca.issue,
    patchset_group_id ),
  # flaky_build_groups is to find the failed builds that have matching successful builds for the same CL/patchset_group/builder_id.
  flaky_build_groups AS (
  SELECT
    pg.cq_name,
    pg.issue,
    pg.patchset_group_id,
    pg.committed,
    build.builder.project AS luci_project,
    build.builder.bucket,
    build.builder.builder,
    ARRAY_AGG( CASE
      # CQ builds have only one patchset, thus the arrary cr-buildbucket.builds.completed_BETA.input.gerrit_changes would effectively have only one element.
        WHEN build.status = 'FAILURE' THEN STRUCT(build.input.gerrit_changes[ORDINAL(1)] AS patchset,  build.id AS build_id,  build.steps)
        ELSE NULL
      END IGNORE NULLS ) AS builds
  FROM
    patchset_groups pg
  CROSS JOIN
    UNNEST(pg.build_ids) AS build_id
  INNER JOIN (
      # Use a sub-query to read ONLY needed data before joining for better performance.
      # https://cloud.google.com/bigquery/query-plan-explanation#pushing_down_filters_to_improve_performance
    SELECT
      *
    FROM
      `cr-buildbucket.builds.completed_BETA`
    WHERE
      create_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day) ) AS build
  ON
    build_id = build.id
  GROUP BY
    pg.cq_name,
    pg.issue,
    pg.patchset_group_id,
    pg.committed,
    build.builder.project,
    build.builder.bucket,
    build.builder.builder
  HAVING
    LOGICAL_OR(build.status = 'FAILURE')
    AND LOGICAL_OR(build.status = 'SUCCESS')),
  # flaky_test_steps_by_build is to find the failed test steps that have matching passing steps in the flaky builds.
  flaky_test_step_pairs_by_build AS (
  SELECT
    fbg.cq_name,
    # Info about the patch.
    build.patchset.host AS gerrit_host,
    build.patchset.project AS gerrit_project,
    fbg.patchset_group_id AS change_group_id,
    build.patchset.change AS change_id,
    build.patchset.patchset AS patchset,
    fbg.committed,
    # Info about the build.
    fbg.luci_project,
    fbg.bucket,
    fbg.builder,
    build.build_id,
    (ARRAY(
      SELECT
        AS STRUCT
        # Group with/without patch runs of the same test step by the normlized step name.
        # For ios-simulator, two normalized step names could be "net_unittests (iPad Air 2 iOS 10.0)" and "net_unittests (iPhone 6s iOS 11.2)".
        REGEXP_REPLACE(step.name, ' [(](with(out)? patch|retry summary)[)]', '') AS normalized_step_name,
        ANY_VALUE(CASE
            WHEN step.name LIKE '%(with patch)%' THEN step.name
            ELSE NULL END) AS step_name_with_patch,
        ANY_VALUE(CASE
            WHEN step.name LIKE '%(without patch)%' THEN step.name
            ELSE NULL END) AS step_name_without_patch
      FROM
        UNNEST(build.steps) step
      WHERE
        step.name LIKE '%(with patch)%'
        OR step.name LIKE '%(without patch)%'
        OR step.name LIKE '%(retry summary)%'
      GROUP BY
        normalized_step_name
      HAVING
        # In a flaky build, a test step is flaky if some tests failed (with patch) while they passed (without patch).
        # In that case, the (retry summary) step failed. https://cs.chromium.org/chromium/build/scripts/slave/recipe_modules/test_utils/api.py?q=_summarize_retried_test
        # Note, a flaky build is a failed build that has a matching passing build for the same CL/patchset_group/builder_id.
        LOGICAL_OR(step.name LIKE '%(with patch)%'
          AND step.status = 'FAILURE')
        AND LOGICAL_OR(step.name LIKE '%(without patch)%')
        AND LOGICAL_OR(step.name LIKE '%(retry summary)%'
          AND step.status = 'FAILURE'))) AS step_pairs
  FROM
    flaky_build_groups fbg,
    fbg.builds AS build ),
  # Find failed tests (Pattern: F -> F -> F -> F) within the flaky test steps.
  flaky_tests AS (
  SELECT
    build.cq_name,
    # Info about the patch.
    build.gerrit_host,
    build.gerrit_project,
    build.change_group_id,
    build.change_id,
    build.patchset,
    build.committed,
    # Info about the build.
    build.luci_project,
    build.bucket,
    build.builder,
    build.build_id,
    # Info about the test.
    step_pair.normalized_step_name,
    tr.test_name,
    ARRAY_AGG( CASE
      # Only keep the failing tests in the step (with patch).
        WHEN step_pair.step_name_with_patch = tr.step_name THEN STRUCT(tr.buildbot_info,  tr.step_name,  tr.chromium_revision,  FORMAT_TIMESTAMP("%Y-%m-%d %H:%M:%S %Z", tr.start_time) AS start_time)
        ELSE NULL
      END IGNORE NULLS ) AS runs
  FROM
    flaky_test_step_pairs_by_build build
  CROSS JOIN
    UNNEST(build.step_pairs) step_pair
  INNER JOIN (
      # This sub-query is to load all tests that are shown as red FAILURE.
      #
      # Get the test results that have a build_id. This is better than just joining directly
      # because empty strings can be filtered out. The other way would be to convert the
      # build_ids to strings and string compare, but that is massively slow. Better to just
      # do this.
    SELECT
      CAST(build_id AS INT64) AS build_id,
      step_name,
      path AS test_name,
      # Use the full path as the test name.
      buildbot_info,
      start_time,
      chromium_revision
    FROM
      `test-results-hrd.events.test_results`
    WHERE
      build_id != ''
      AND ARRAY_LENGTH(run.actual) = 4
      AND EXISTS(  # Has at least one unexpected run.
      SELECT
        a
      FROM
        UNNEST(run.actual) a
      WHERE
        a NOT IN UNNEST(run.expected))
      AND run.actual[ORDINAL(4)] NOT IN (  # Last retry is not a passing status.
        'PASS',
        # REBASELINE, NEEDSREBASELINE, NEEDSMANUALREBASELINE - Layout test
        # specific. Considers all *BASELINE results non-failures.
        'REBASELINE',
        'NEEDSREBASELINE',
        'NEEDSMANUALREBASELINE' )
      AND _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 day)) tr
  ON
    build.build_id = tr.build_id
    AND (step_pair.step_name_with_patch = tr.step_name
      OR step_pair.step_name_without_patch = tr.step_name)
  GROUP BY
    build.cq_name,
    # Info about the patch.
    build.gerrit_host,
    build.gerrit_project,
    build.change_group_id,
    build.change_id,
    build.patchset,
    build.committed,
    # Info about the build.
    build.luci_project,
    build.bucket,
    build.builder,
    build.build_id,
    # Info about the test.
    step_pair.normalized_step_name,
    tr.test_name
  HAVING
    # Flaky tests are those that failed (with patch) but passed (without patch).
    LOGICAL_OR(tr.step_name LIKE '%(with patch)%')
    AND NOT LOGICAL_OR(tr.step_name LIKE '%(without patch)%'))
SELECT
  ft.cq_name,
  # Info about the patch.
  ft.gerrit_host,
  ft.gerrit_project,
  ft.change_group_id,
  ft.change_id,
  ft.patchset,
  ft.committed,
  # Info about the build.
  ft.luci_project,
  ft.bucket,
  ft.builder,
  ft.build_id,
  run.buildbot_info.*,
  # Info about the test.
  run.step_name,
  ft.test_name,
  run.chromium_revision,
  run.start_time
FROM
  flaky_tests ft,
  ft.runs AS run
