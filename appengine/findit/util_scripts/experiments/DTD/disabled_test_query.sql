  # To detect disabled tests within the past 2 days.
  
  # Assumtions for disabled tests in this query are:
  # 1. A disabled test should have ['SKIP'] for run.actual 

SELECT path, step_name, buildbot_info.builder_name, buildbot_info.builder_number, run.bugs
FROM `test-results-hrd.events.test_results`
WHERE
_PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 2 day)
AND 'SKIP' IN UNNEST(run.expected)
