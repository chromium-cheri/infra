/*
Failing steps table.
Each row represents a step that has failed in the most recent run of the
given builder (bucket, project etc).
As the status of the build system changes, so should the contents of this
view.
*/
CREATE OR REPLACE VIEW `APP_ID.events.failing_steps_PROJECT`
AS
/* Currently failing steps on currently failing builders */
SELECT
  b1.builder.project,
  b1.builder.bucket,
  b1.builder.builder,
  b1.number,
  b2.mastername,
  step.name step_name,
  step.status AS step_status,
  output.gitiles_commit.host AS git_host,
  output.gitiles_commit.project AS git_project,
  output.gitiles_commit.ref AS git_ref,
  output.gitiles_commit.id AS git_id,
  output.gitiles_commit.position AS git_position
FROM
  `cr-buildbucket.PROJECT.completed_builds_BETA` AS b1,
  UNNEST(steps) AS step
INNER JOIN (
  SELECT
    mastername,
    status,
    builder,
    number,
    position
  FROM
    `APP_ID.events.latest_build_status_PROJECT`
  WHERE
    status = "FAILURE" ) AS b2
ON
  b1.builder.builder = b2.builder
  AND b1.number = b2.number
WHERE
  step.status = "FAILURE"
  AND output.gitiles_commit.position IS NOT NULL
GROUP BY
  1,
  2,
  3,
  4,
  5,
  6,
  7,
  8,
  9,
  10,
  11, 12
ORDER BY
  1,
  2,
  3,
  4,
  5 DESC;
