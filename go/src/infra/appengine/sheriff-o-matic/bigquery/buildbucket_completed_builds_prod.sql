CREATE MATERIALIZED VIEW
  `sheriff-o-matic.materialized.buildbucket_completed_builds_prod` 
  PARTITION BY DATE(create_time)
  CLUSTER BY `project`, bucket, builder, id
  AS
SELECT
  id,
  builder.`project` AS `project`,
  builder.bucket AS bucket,
  builder.builder AS builder,
  number,
  status,
  create_time,
  end_time,
  critical,
  input,
  output,
  steps
FROM
  `cr-buildbucket.raw.completed_builds`
WHERE
  NOT input.experimental
  AND ( builder.PROJECT IN ('chromeos',
      'fuschia',
      'angle')
    OR (JSON_EXTRACT_STRING_ARRAY(input.properties,
        "$.sheriff_rotations") IS NOT NULL
      AND ARRAY_LENGTH(JSON_EXTRACT_STRING_ARRAY(input.properties,
          "$.sheriff_rotations")) > 0
      AND (builder.PROJECT IN ('chromium',
          'chrome')
        OR STARTS_WITH(builder.PROJECT, 'chromium-m')
        OR STARTS_WITH(builder.PROJECT, 'chrome-m'))))