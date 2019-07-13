/*
Step status transition table.
This view represents status transitions for build steps over time.
Each row represents a build where the step produced a different status
output that it did in the previous run (on that builder etc).
*/
CREATE OR REPLACE VIEW `APP_ID.events.step_status_transitions_PROJECT`
AS
SELECT
  end_time,
  MAX(git_position) AS git_position,
  MAX(git_host) AS git_host,
  MAX(git_project) AS git_project,
  MAX(git_ref) AS git_ref,
  MAX(git_id) AS git_id,
  MAX(previous_position) AS previous_position,
  project,
  bucket,
  builder,
  JSON_EXTRACT_SCALAR(properties,
    "$['mastername']") AS mastername,
  MAX(number) AS build_number,
  step_name,
  step_status,
  previous_status
FROM (
  SELECT
    b.end_time AS end_time,
    b.builder.project AS project,
    b.builder.bucket AS bucket,
    b.builder.builder AS builder,
    b.input.properties AS properties,
    b.number,
    output.gitiles_commit.host AS git_host,
    output.gitiles_commit.project AS git_project,
    output.gitiles_commit.ref AS git_ref,
    output.gitiles_commit.id AS git_id,
    output.gitiles_commit.position AS git_position,
    b.id AS id,
    step.name AS step_name,
    step.status AS step_status,
    LAG(step.status) OVER (PARTITION BY b.builder.project, b.builder.bucket, b.builder.builder, step.name ORDER BY b.output.gitiles_commit.position) AS previous_status,
    LAG(b.output.gitiles_commit.position) OVER (PARTITION BY b.builder.project, b.builder.bucket, b.builder.builder, step.name ORDER BY b.output.gitiles_commit.position) AS previous_position
  FROM
    `cr-buildbucket.PROJECT.completed_builds_BETA` b,
    UNNEST(steps) AS step
  WHERE
    b.builder.bucket != 'try' # Skip trybots.
    AND b.output.gitiles_commit.position IS NOT NULL
  ORDER BY
    1,
    2,
    3,
    4,
    5 DESC ) # Return most recent build numbers first.
WHERE
  step_status != previous_status
GROUP BY
  1,
  8,
  9,
  10,
  11,
  13,
  14,
  15
ORDER BY
  1 DESC
