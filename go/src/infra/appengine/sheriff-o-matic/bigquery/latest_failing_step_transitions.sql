/*
Latest failing step transitions table.
Each row in this view represents the most recent transition from
"SUCCESS" to "FAILURE" for the given step and builder.
A build step may currently be passing, but still have a row in this table
because it does not consider transitions from "FAILURE" to "SUCCESS"
(or any other transitions).
*/
CREATE OR REPLACE VIEW `APP_ID.events.latest_failing_step_transitions_PROJECT`
AS
  /* Latest transitions from SUCCESS -> FAILURE */
SELECT
  s.project,
  s.bucket,
  s.builder,
  s.build_number,
  s.end_time,
  s.step_name,
  s.previous_status,
  s.step_status,
  s.previous_position,
  s.git_position,
  s.git_id
FROM
  `APP_ID.events.step_status_transitions_PROJECT` s
JOIN (
  SELECT
    project,
    bucket,
    builder,
    step_name,
    previous_status,
    step_status,
    MAX(previous_position) AS prev,
    MAX(git_position) AS curr
  FROM
    `APP_ID.events.step_status_transitions_PROJECT`
  WHERE
    step_status = "FAILURE"
    AND previous_Status = "SUCCESS"
  GROUP BY
    1,
    2,
    3,
    4,
    5,
    6) AS t
ON
  s.project = t.project
  AND s.bucket = t.bucket
  AND s.builder = t.builder
  AND s.step_name = t.step_name
  AND s.previous_status = t.previous_status
  AND s.step_status = t.step_status
  AND s.previous_position = t.prev
  AND s.git_position = t.curr
ORDER BY
  1,
  2,
  3,
  4,
  5,
  6,
  7;
