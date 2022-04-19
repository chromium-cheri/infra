CREATE MATERIALIZED VIEW
  `sheriff-o-matic.materialized.chromium_ci_test_results`
PARTITION BY
  DATE(partition_time)
CLUSTER BY
  build_id, step_name, test_name AS
with tests as (
SELECT
    r.partition_time as partition_time ,
    SUBSTR(r.exported.id, 7) AS build_id,
    step_tag.value as step_name,
    name_tag.value as test_name  
FROM
  `chrome-luci-data.chromium.ci_test_results` as r cross join unnest((ARRAY_CONCAT(tags, parent.tags))) as step_tag cross join unnest((ARRAY_CONCAT(tags, parent.tags))) as name_tag
WHERE
  step_tag.key = 'step_name' and name_tag.key = 'test_name'
  AND NOT expected
  AND status != 'PASS'
)
SELECT
    build_id,
    step_name,
    test_name,
    partition_time,
FROM
  tests
GROUP BY
  build_id,
  step_name,
  test_name,
  partition_time
