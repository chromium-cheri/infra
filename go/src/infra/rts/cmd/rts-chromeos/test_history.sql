WITH
  parent_build_ids AS (
    SELECT
      id,
      (
        SELECT CAST(t.value AS INT64)
        FROM b.tags t
        WHERE t.key = 'parent_buildbucket_id'
      ) AS parent_build_id
    FROM chromeos_ci_eng.buildbucket_builds b
  ),
  test_results AS (
    SELECT
      (
        SELECT CAST(t.value AS INT64)
        FROM b.tags t
        WHERE t.key = 'parent_buildbucket_id'
      ) AS parent_build_id,
      REGEXP_EXTRACT(s.name, r"(tast.*)") AS test_name,
      (SELECT t.value FROM b.tags t WHERE t.key = 'label-board') AS board
    FROM chromeos_ci_eng.buildbucket_builds b
    CROSS JOIN UNNEST(steps) s
    WHERE
      s.name LIKE "test results|%tast.%"
      AND builder.builder = "test_runner"
      AND s.status = "FAILURE"
  )
SELECT
  orch_builds.id AS orch_id,
  UNIX_SECONDS(orch_builds.end_time) AS orch_end_time_seconds,
  test_results.test_name,
  board,
  gerrit_change.host,
  gerrit_change.project,
  gerrit_change.change,
  gerrit_change.patchset,
  ARRAY_TO_STRING(file, ",") AS files
FROM test_results
JOIN parent_build_ids ctp_builds
  ON test_results.parent_build_id = ctp_builds.id
JOIN chromeos_ci_eng.buildbucket_builds orch_builds
  ON ctp_builds.parent_build_id = orch_builds.id
CROSS JOIN UNNEST(orch_builds.input.gerrit_changes) gerrit_change
JOIN chromeos_ci_data.chromiumos_changes cc
  ON
    gerrit_change.change = cc.change_number
    AND REPLACE(gerrit_change.host, "-review.googlesource.com", "") = cc.host
WHERE
  orch_builds.status = "FAILURE"
  ORDER BY orch_end_time_seconds DESC
LIMIT 10000;
