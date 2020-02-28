-- One row per "not useful" report,
-- with change ID, and comment details.
SELECT
  time,
  change,
  revision_number,
  type,
  analyzer,
  c.category,
  c.message,
  c.path,
  comment_id
FROM
  `tricium-prod.events.feedback`
CROSS JOIN
  UNNEST(comments) AS c
INNER JOIN
  `tricium-prod.analyzer.change_comment_ids`
ON
  c.id = comment_id
WHERE
  type = "NOT_USEFUL"
ORDER BY
  time DESC;
