-- This view contains one row per comment,
-- and includes both change ID and comment ID.
SELECT
  gerrit_revision.change,
  revision_number,
  flattened_comments.comment.id AS comment_id,
  flattened_comments.analyzer AS analyzer,
  flattened_comments.comment.category AS category,
  flattened_comments.comment.path AS comment_path
FROM
  `tricium-prod.analyzer.results`
CROSS JOIN
  UNNEST(comments) AS flattened_comments
