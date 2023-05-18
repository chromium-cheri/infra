CREATE MATERIALIZED VIEW %s.test_results.file_metrics
PARTITION BY date
CLUSTER BY component
AS (
  SELECT
    date,
    file_name,
    component,
    ARRAY_AGG(test_id) AS test_ids,
    ANY_VALUE(repo) AS repo,
    ANY_VALUE(project) AS project,
    SUM(num_runs) AS num_runs,
    SUM(num_failures) AS num_failures,
    SUM(num_flake) AS num_flake,
    AVG(avg_runtime)	AS avg_runtime,
    SUM(total_runtime) AS total_runtime,
  FROM
    %s.test_results.test_metrics AS day_metrics
  GROUP BY
    file_name, date, component
)
