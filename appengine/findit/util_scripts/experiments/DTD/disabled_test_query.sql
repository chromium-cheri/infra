select buildbot_info.builder_name, step_name, path
from `test-results-hrd.events.test_results`
where
_PARTITIONTIME >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 2 day)
and 'SKIP' in UNNEST(run.expected)