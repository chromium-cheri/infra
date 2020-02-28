-- analyzer.comment_latency contains one row per comment post time,
-- with the latency between analyze request time and comment post time.
SELECT
  c.analyzer,
  TIMESTAMP_TRUNC(requested_time, SECOND) AS requested_time_seconds,
  TIMESTAMP_TRUNC(c.created_time, SECOND) AS created_time_seconds,
  TIMESTAMP_DIFF(created_time, requested_time, SECOND) AS latency_seconds,
  COUNT(*) AS num_comments,
FROM
  `tricium-prod.analyzer.results`,
  UNNEST(comments) AS c
GROUP BY
  analyzer,
  requested_time_seconds,
  created_time_seconds,
  latency_seconds
ORDER BY
  requested_time_seconds
