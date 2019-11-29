CREATE OR REPLACE VIEW `APP_ID.PROJECT_NAME.failing_steps`
AS
/*
Failing steps table.
Each row represents a step that has failed in the most recent run of the
given builder (bucket, project etc).
As the status of the build system changes, so should the contents of this
view.
*/
WITH
  latest_builds AS (
  SELECT
    b.builder.project,
    b.builder.bucket,
    b.builder.builder,
    JSON_EXTRACT_SCALAR(input.properties,
      "$.mastername") AS mastername,
    ARRAY_AGG(b
    ORDER BY
      # Latest, meaning sort by commit position if it exists, otherwise by the build id or number.
      b.output.gitiles_commit.position DESC, id, number DESC
    LIMIT
      1)[
  OFFSET
    (0)] latest
  FROM
    `cr-buildbucket.PROJECT_NAME.builds` AS b
  WHERE
    create_time > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
  GROUP BY
    1,
    2,
    3,
    4),
  recent_tests AS (
    WITH tests_with_num_expected_run AS (
      SELECT
        tr.build_id,
        tr.step_name,
        tr.path,
        tr.run,
        (
          SELECT (
            COUNTIF(actual='PASS' OR actual in UNNEST(tr.run.expected))
          ) FROM UNNEST(tr.run.actual) as actual
        )as num_expected_run
      FROM `test-results-hrd.events.test_results` tr
      WHERE start_time > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 1 DAY)
    )
    SELECT
      build_id,
      step_name,
      path,
      run
    FROM
      tests_with_num_expected_run
    WHERE run.is_unexpected OR num_expected_run = 0
  )
SELECT
  project,
  bucket,
  builder,
  latest.number,
  b.latest.id build_id,
  JSON_EXTRACT_SCALAR(latest.input.properties,
    "$.mastername") AS mastername,
  s.name step,
  ANY_VALUE(b.latest.status) status,
  ANY_VALUE(b.latest.output.gitiles_commit) output_commit,
  ANY_VALUE(b.latest.input.gitiles_commit) input_commit,
  FARM_FINGERPRINT(STRING_AGG(tr.path, "\n"
    ORDER BY
      tr.path)) AS test_names_fp,
  STRING_AGG(tr.path, "\n"
  ORDER BY
    tr.path
  LIMIT
    40) AS test_names_trunc,
  COUNT(tr.path) AS num_tests
FROM
  latest_builds b,
  b.latest.steps s
LEFT OUTER JOIN
  recent_tests tr
ON
  SAFE_CAST(tr.build_id AS int64) = b.latest.id
  AND tr.step_name = s.name
WHERE
  (b.latest.status = 'FAILURE' AND s.status = 'FAILURE')
  OR
  (
    b.latest.status = 'INFRA_FAILURE'
    AND (s.status = 'INFRA_FAILURE' OR s.status = 'CANCELED')
  )
GROUP BY
  1,
  2,
  3,
  4,
  5,
  6,
  7
