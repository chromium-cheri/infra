-- This view has one row per comment that has a not useful report,
-- and contains comment details.
SELECT
  DISTINCT comment_id,
  time,
  type,
  analyzer,
  category,
FROM
  `tricium-prod.events.analyzer_event_type`
WHERE
  type = "NOT_USEFUL"
ORDER BY
  time DESC;
