WITH
  recent_tests AS (
  SELECT
    tr.build_id,
    tr.step_name,
    tr.path,
    tr.run
  FROM
    `test-results-hrd.events.test_results` tr
  WHERE
    _PARTITIONTIME > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 1 DAY) )
SELECT
  project,
  bucket,
  builder,
  mastername,
  step,
  fs.id,
  STRING_AGG(tr.path, "\n"
  ORDER BY
    tr.path
  LIMIT
    10) AS test_names_trunc,
  COUNT(tr.path) AS num_tests
FROM
  `sheriff-o-matic-staging.events.failing_steps` fs
LEFT OUTER JOIN
  recent_tests tr
ON
  SAFE_CAST(tr.build_id AS int64) = fs.id
  AND tr.step_name = fs.step
GROUP BY
  1,
  2,
  3,
  4,
  5,
  6