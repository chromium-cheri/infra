/*
Sheriffable failures table.
This view represents a set of steps that are currently failing,
and for each includes information about when (commit position, build number)
the step began failing in the latest run of failures.
This is the view that the bigquery analyzer will poll to collect alertable failures.
*/
CREATE OR REPLACE VIEW `APP_ID.events.sheriffable_failures_PROJECT`
AS
SELECT
  t.project AS Project,
  t.bucket AS Bucket,
  t.builder AS Builder,
  s.mastername AS MasterName,
  t.step_name AS StepName,
  t.build_number AS BuildRangeBegin,
  s.number AS BuildRangeEnd,
  t.previous_position AS CPRangeBegin,
  t.git_position AS CPRangeEnd,
  t.end_time AS StartTime,
  s.git_project AS GitProject,
  s.git_ref AS GitRef,
  s.git_host AS GitHost,
  s.git_id AS GitHashEnd,
  t.git_id AS GitHashBegin
FROM
  `APP_ID.events.failing_steps_PROJECT` s
JOIN
  `APP_ID.events.latest_failing_step_transitions_PROJECT` t
ON
  s.project = t.project
  AND s.bucket = t.bucket
  AND s.builder = t.builder
  AND s.step_name = t.step_name
WHERE
  s.step_status = "FAILURE"
  AND t.previous_status = "SUCCESS"
  AND t.step_status = "FAILURE"
ORDER BY
  1,
  2,
  3,
  4,
  5,
  6,
  7,
  8,
  9;
