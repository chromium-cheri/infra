-- 

SELECT
  time,
  change,
  revision_number,
  type,
  analyzer,
  c.category,
  c.message,
  c.path,
  commentID
FROM
  `tricium-prod.events.feedback`
CROSS JOIN
  UNNEST(comments) AS c
INNER JOIN
  `tricium-prod.analyzer.change_comment_ids`
ON
  c.id = commentID
WHERE
  type = "NOT_USEFUL"
