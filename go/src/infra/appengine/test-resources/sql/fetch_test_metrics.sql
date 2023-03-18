SELECT
  date,
  test_id,
  test_name,
  file_name,
  test_suite,
  team,
  @metrics
FROM
  `chromium-test-resources.test_results.test_metrics`
WHERE
  DATE(date) IN UNNEST(@dates)
  AND (@team IS NULL OR team = @team)
LIMIT @page_size OFFSET @page_token
