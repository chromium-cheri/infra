/*
Latest build status table.
Each row represents the latest build status of each builder.
The number of rows should equal the number of builders in the given
project, thus one row per builder.
As the state of the build system changes, so should the contents
of this view.
*/
CREATE OR REPLACE VIEW `APP_ID.events.latest_build_status_PROJECT`
AS
SELECT
  status,
  b1.builder.project,
  b1.builder.bucket,
  b1.builder.builder,
  b2.mastername,
  MAX(b1.number) AS number,
  MAX(output.gitiles_commit.position) AS position
FROM
  `cr-buildbucket.PROJECT.completed_builds_BETA` AS b1
INNER JOIN (
  SELECT
    mastername,
    builder,
    number,
    position
  FROM (/* Latest builds for each builder */
    SELECT
      builder.project,
      builder.bucket,
      builder.builder,
      JSON_EXTRACT_SCALAR(input.properties,
        "$['mastername']") AS mastername,
      MAX(number) AS number,
      MAX(output.gitiles_commit.position) AS position
    FROM
      `cr-buildbucket.PROJECT.completed_builds_BETA`
    WHERE
      output.gitiles_commit.position IS NOT NULL
    GROUP BY
      1,
      2,
      3,
      4 ) ) AS b2
ON
  b1.builder.builder = b2.builder
  AND b1.number = b2.number
WHERE
  output.gitiles_commit.position IS NOT NULL
GROUP BY
  1,
  2,
  3,
  4,
  5
ORDER BY
  5,
  6,
  7 DESC;
