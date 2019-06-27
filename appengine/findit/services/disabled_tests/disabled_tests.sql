  # To detect disabled tests within the past 1 day.
  #
  # Assumptions for the disabled tests in this query are:
  # 1. A disabled test should have ['SKIP'] for run.expected
SELECT
  path as test_name,
  step_name,
  buildbot_info.master_name,
  buildbot_info.builder_name,
  buildbot_info.build_number,
  run.bugs
FROM
  `test-results-hrd.events.test_results`
WHERE
  _PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 2 day)
  AND 'SKIP' IN UNNEST(run.expected)
