-- Proportion of comments that were "fixed" for each analyzer by date.
--
-- "Efficacy" for Tricium analyzers is a proxy for how useful the analyzer's
-- comments are; it is the proportion of the total comments that were posted
-- that were *not* posted on the final patchset.
SELECT
  TotalComments.requested_date,
  TotalComments.analyzer,
  TotalComments.category,
  TotalComments.num_comments AS total_comments,
  LastComments.num_comments AS last_comments,
  1 - (LastComments.num_comments / TotalComments.num_comments) AS efficacy
FROM
  `tricium-prod.analyzer.selected_comments` AS TotalComments
JOIN
  `tricium-prod.analyzer.last_revision_selected_comments` AS LastComments
ON
  TotalComments.requested_date = LastComments.requested_date
ORDER BY
  requested_date DESC;
