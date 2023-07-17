WITH builds AS (
  -- Get the builder name and task_id to connect to the swarming tasks
  SELECT
    b.builder.builder,
    b.infra.swarming.task_id
  FROM
    `cr-buildbucket.chromium.builds` b
  WHERE
    DATE(create_time) > DATE_SUB(CURRENT_DATE(), INTERVAL 7 DAY)
), deduped_swarming_times AS (
  -- task_results_summary is known to have duplicate rows, dedupe them
  SELECT
    ANY_VALUE(request.parent_task_id) AS build_task_id,
    ANY_VALUE(TIMESTAMP_DIFF(t.end_time, t.start_time, SECOND)) AS swarming_time,
    ANY_VALUE((SELECT SUBSTR(i, 12) FROM t.request.tags i WHERE i LIKE 'test_suite:%' LIMIT 1)) test_suite,
  FROM
    `chromium-swarm.swarming.task_results_summary` t
  WHERE
    DATE(create_time) > DATE_SUB(CURRENT_DATE(), INTERVAL 7 DAY)
  GROUP BY task_id
  ), swarming_times AS (
  -- Get the total swarming time for each builder/test_suite
  SELECT
    build_task_id,
    builder,
    test_suite,
    SUM(swarming_time) AS swarming_time,
  FROM
    deduped_swarming_times t, builds b
  WHERE
    build_task_id = b.task_id
  GROUP BY build_task_id, builder, test_suite
), builder_suite_average AS (
  -- Average those builder/test_suites
  SELECT
    test_suite,
    builder,
    AVG(swarming_time) AS swarming_time,
  FROM swarming_times
  GROUP BY test_suite, builder
), metrics_builder_suite AS (
  -- Get the expected total runtime per builder/suite from the dashboard's database
  SELECT
    SUM(total_runtime) AS total_runtime,
    builder,
    test_suite
  FROM chrome-resources-staging.test_results.raw_metrics
  WHERE
    `date` > DATE_SUB(CURRENT_DATE(), INTERVAL 7 DAY)
  GROUP BY
    builder, test_suite
)

SELECT
  -- Get the correlation, the closer to 1 the better
  CORR(total_runtime, swarming_time) correlation,
FROM metrics_builder_suite INNER JOIN builder_suite_average USING (test_suite, builder)
WHERE total_runtime IS NOT NULL AND swarming_time IS NOT NULL