-- Proportion of comments marked "not useful" by analyzer by date.
WITH
  NotUsefulCounts AS (
  SELECT
    DATE(time) AS report_date,
    analyzer,
    COUNT(*) AS not_useful_count
  FROM
    `tricium-prod.events.not_useful_comments`
  GROUP BY
    analyzer,
    report_date),
  TotalCounts AS (
  SELECT
    DATE(time) AS report_date,
    analyzer,
    COUNT(*) AS total_count
  FROM
    `tricium-prod.events.analyzer_event_type`
  WHERE
    type = 'COMMENT_POST'
  GROUP BY
    analyzer,
    report_date)
SELECT
  TotalCounts.report_date,
  TotalCounts.analyzer,
  NotUsefulCounts.not_useful_count,
  TotalCounts.total_count,
  NotUsefulCounts.not_useful_count / TotalCounts.total_count AS proportion
FROM
  NotUsefulCounts
INNER JOIN
  TotalCounts
ON
  NotUsefulCounts.report_date = TotalCounts.report_date
  AND NotUsefulCounts.analyzer = TotalCounts.analyzer
ORDER BY
  TotalCounts.report_date DESC,
  TotalCounts.analyzer ASC;
