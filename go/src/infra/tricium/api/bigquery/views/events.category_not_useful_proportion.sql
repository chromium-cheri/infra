-- Proportion of comments marked "not useful" by category by day.
WITH
  NotUsefulCounts AS (
  SELECT
    DATE(time) AS day,
    category,
    analyzer,
    COUNT(*) AS not_useful_count
  FROM
    `tricium-prod.events.comments_not_useful`
  GROUP BY
    category,
    analyzer,
    day),
  TotalCounts AS (
  SELECT
    DATE(time) AS day,
    category,
    analyzer,
    COUNT(*) AS total_count
  FROM
    `tricium-prod.events.analyzer_event_type`
  WHERE
    type = 'COMMENT_POST'
  GROUP BY
    category,
    analyzer,
    day)
SELECT
  TotalCounts.day,
  TotalCounts.analyzer,
  NotUsefulCounts.not_useful_count,
  TotalCounts.total_count,
  NotUsefulCounts.not_useful_count / TotalCounts.total_count AS proportion
FROM
  NotUsefulCounts
INNER JOIN
  TotalCounts
ON
  NotUsefulCounts.day = TotalCounts.day
  AND NotUsefulCounts.analyzer = TotalCounts.analyzer
ORDER BY
  TotalCounts.day DESC,
  TotalCounts.category ASC;
