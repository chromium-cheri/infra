-- Summary of the proportion of comments that were "fixed"
-- for each analyzer.
--
-- "Efficacy" for Tricium analyzers is a proxy for how useful the
-- analyzer's comments are; it is the proportion of the total comments
-- that were posted that were *not* posted on the final patchset.
--
-- Depends on analyzer.total_comments and analyzer.last_comments.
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
  analyzer ASC;
