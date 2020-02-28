SELECT
  total_comments.analyzer,
  total_comments.total_comments,
  last_comments.last_comments,
  1 - (last_comments.last_comments / total_comments.total_comments) AS efficacy
FROM
  `tricium-prod.analyzer.total_comments` AS total_comments
JOIN
  `tricium-prod.analyzer.last_comments` AS last_comments
ON
  total_comments.analyzer = last_comments.analyzer
ORDER BY
  analyzer
