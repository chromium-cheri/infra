-- This view contains one row per post or not useful event
-- and contains extra information about the change and comment
-- category and message.
SELECT
  time,
  flattened_comments.id AS comment_id,
  change,
  revision_number,
  type,
  SPLIT(flattened_comments.category, "/")[OFFSET(0)] AS analyzer,
  flattened_comments.category AS category,
  flattened_comments.message
FROM
  `tricium-prod.events.feedback`
CROSS JOIN
  UNNEST(comments) AS flattened_comments
INNER JOIN
  `tricium-prod.analyzer.change_comment_ids`
ON
  flattened_comments.id = comment_id
