DECLARE start_ts TIMESTAMP DEFAULT '2022-05-04';
DECLARE end_ts TIMESTAMP DEFAULT '2022-05-05';

CREATE TEMP FUNCTION categorize_cq_attempt(start_time timestamp, end_time timestamp, builds ARRAY<STRUCT<builder string, number int64, origin string, create_time timestamp, start_time timestamp, end_time timestamp>>)
  RETURNS struct<builder string, reason string, attributes array<struct<label string, value numeric>>>
  LANGUAGE js AS
"""
  function diffMin(a, b) {
    return (a.getTime() - b.getTime()) / 1000 / 60
  }
  // Checks if {b} happens less than {tol} minutes after {a}
  // Also returns true if {b} happens before {a}
  function within(a, b, tol = 5) {
    return diffMin(b, a) < tol
  }
  var res = {
    'attributes': []
  };
  if (builds.length == 0) {
    return {
      'builder': null,
      'reason': 'no_builds',
    };
  }

  if (!within(builds[0].end_time, end_time)) {
    res.reason = 'tree_closed';
    res.attributes.push({
      'label': 'tree_wait',
      'value': diffMin(end_time, builds[0].end_time),
    })
  }

  // If the build spans the full duration of the attempt.
  if (within(start_time, builds[0].create_time) && within(builds[0].end_time, end_time)) {
    res.builder = builds[0].builder;
    res.reason = 'long_pole';
    if (!within(builds[0].create_time, builds[0].start_time)) {
      res.attributes.push({
        'label': 'pending',
        'value': diffMin(builds[0].start_time, builds[0].create_time),
      })
    }
    return res;
  }

  // If the build doesn't span the full duration
  if (within(builds[0].end_time, end_time)) {
    let retries = 0;
    let totalRuntime = diffMin(builds[0].end_time, builds[0].start_time)
    for (let i = 1; i < builds.length; i++) {
      if (builds[i].builder === builds[0].builder) {
        retries++;
        totalRuntime += diffMin(builds[i].end_time, builds[i].start_time)
      }
    }
    if (retries > 0) {
      res.builder = builds[0].builder;
      res.reason = 'retries';
      res.attributes.push({
        'label': 'retries',
        'value': retries,
      });
      res.attributes.push({
        'label': 'total_runtime',
        'value': totalRuntime,
      });
      return res;
    }
  }
  return res;
""";

with attempts as (
select cq.key,
       any_value(cq.gerrit_changes[SAFE_OFFSET(0)].change || '/' || cq.gerrit_changes[SAFE_OFFSET(0)].patchset) change,
       any_value(cq.status) status,
       any_value((select any_value(t.value) from b.tags t where t.key = 'cq_cl_owner')) owner,
       any_value(cq.start_time) start_time,
       any_value(cq.end_time) end_time,
       any_value(timestamp_diff(cq.end_time, cq.start_time, MINUTE)) runtime_min,
       array_agg(struct(b.builder.builder, b.number, cqb.origin, b.create_time, b.start_time, b.end_time) order by b.end_time DESC) builds
from `commit-queue.chromium.attempts` cq,
     unnest(cq.builds) cqb join `cr-buildbucket.chrome.builds` b using (id)
where cq.partition_time between start_ts and end_ts and cq.start_time between start_ts and end_ts and cq.end_time between start_ts and end_ts
 and b.create_time between timestamp_sub(start_ts, INTERVAL 4 HOUR) and end_ts
 and cq.gerrit_changes[SAFE_OFFSET(0)].mode = 'FULL_RUN'
 and cqb.critical = true
 -- and cq.key = '7e2e0df422643cac'
 group by cq.key
)
-- select * from attempts order by runtime_min desc;
select * from (select categorize_cq_attempt(a.start_time, a.end_time, a.builds) category, a.* from attempts a where runtime_min >= 45) where category.reason is null order by runtime_min desc;