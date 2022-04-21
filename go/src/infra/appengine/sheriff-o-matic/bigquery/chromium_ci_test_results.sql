CREATE MATERIALIZED VIEW
  `sheriff-o-matic.materialized.chromium_ci_test_results`
PARTITION BY
  DATE(partition_time)
CLUSTER BY
  build_id, step_name, test_name AS
with tests as (
SELECT
    r.partition_time as partition_time ,
    SUBSTR(r.exported.id, 7) AS build_id,
    step_tag.value as step_name,
    name_tag.value as test_name,
    test_id,
    variant_hash
FROM
  `chrome-luci-data.chromium.ci_test_results` as r cross join unnest((ARRAY_CONCAT(tags, parent.tags))) as step_tag cross join unnest((ARRAY_CONCAT(tags, parent.tags))) as name_tag
WHERE
  step_tag.key = 'step_name' and name_tag.key = 'test_name'  
),
clusters as (
    SELECT 
    SUBSTR(ingested_invocation_id, 7) as build_id,
    test_id,
    variant_hash,
    CONCAT(cluster_algorithm, '/', cluster_id) as cluster_name
    FROM `chops-weetbix-dev.chromium.clustered_failures`
    WHERE is_ingested_invocation_blocked and exoneration_status = 'NOT_EXONERATED'    
)
SELECT
    tests.build_id as build_id,
    step_name,
    test_name,
    array_agg(cluster_name order by cluster_name) as cluster_names,
    partition_time    
FROM
  tests join clusters on tests.build_id = clusters.build_id and tests.test_id = clusters.test_id and tests.variant_hash = clusters.variant_hash
GROUP BY
  tests.build_id,
  step_name,
  test_name,
  partition_time
