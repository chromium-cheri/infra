package main

const (
	mainQuery = `
	
	WITH
	  tagged_builds AS (
		SELECT
		  
		  (SELECT tag.value FROM UNNEST(tags) AS tag WHERE tag.key = 'user_agent') AS userAgent,
		  (SELECT tag.value FROM UNNEST(tags) AS tag WHERE tag.key = 'suite-scheduler-config') AS config,
		  JSON_QUERY(output.properties, '$.build_cost') AS buildCost,
		  JSON_QUERY(output.properties, '$.build_cost_missing_children') AS testRunners,
		  id,
		  TIMESTAMP_DIFF(end_time,start_time, SECOND) as duration,
		  EXTRACT(DAY FROM start_time) AS day,
  		  EXTRACT(HOUR FROM start_time) AS hour,
	
		FROM
		  ` + "`cr-buildbucket.chromeos.builds`" + `
		WHERE
		  builder.builder = 'cros_test_platform'
		  AND create_time BETWEEN TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 35 DAY)
                       AND TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 5 DAY)
		  AND (
			SELECT tag.value
			FROM UNNEST(tags) AS tag
			WHERE tag.key = 'suite-scheduler-config'
		  ) IS NOT NULL
		  AND ARRAY_LENGTH(JSON_EXTRACT_ARRAY(output.properties, '$.build_cost_missing_children')) > 0
	  )
	  
	SELECT
	  *
	FROM
	  tagged_builds
	WHERE
	  userAgent = 'kron'
	`
	durationQuery = `
	SELECT
	id,TIMESTAMP_DIFF(end_time, start_time, SECOND)
	FROM
	` + "`cr-buildbucket.chromeos.builds`" + `
	WHERE
	builder.builder = 'test_runner'
	AND id IN (%s)`
)
