-- One row per comment with a not useful report.
SELECT
  DISTINCT commentID,
  time,
  type,
  analyzer,
  category,
  message
FROM
  `tricium-prod.events.analyzer_event_type`
WHERE
  type = 'NOT_USEFUL'
ORDER BY
  time DESC;
