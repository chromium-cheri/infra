// Copyright 2015 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"fmt"
	"time"

	"go.chromium.org/luci/server/router"
)

const testResultsQuery = `
  SELECT
    master_name,
    builder_name,
    build_number,
    t.test_name,
    t.actual,
    t.expected,
  FROM
    plx.google.chrome_infra.test_results.last%ddays, UNNEST(tests) AS t
  WHERE
    master_name = @master
  AND
    builder_name = @builder
  AND
    step_name = @step
  AND
    t.test_name = @testname
  ORDER BY
    usec_since_epoch DESC
  LIMIT 30
`

// TODO(jojwang):
// executeBQQuery(ctx context.Context, bq *bigquery.Service, query string, params []*bigquery.QueryParamter) ([]*bigquery.TableRow, error)

// AtachTestResults returns alerts with TestResults information attached.
func AttachTestResults(ctx *router.Context, startTime time.Time, master, builder, step, test string) {
	c := ctx.Context
	diff := time.Now().sub(startTime)
	daysAgo := int(diff.Hours() / 24)
	query := fmt.Sprintf(testResultsQuery, daysAgo)
	queryParams := []*bigquery.QueryParamters{
		{
			Name:           "master",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: master},
		}, {
			Name:           "builder",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: builder},
		}, {
			Name:           "step",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: step},
		}, {
			Name:           "testname",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: test},
		},
	}

	// rows, err := executeBQQuery(c, bq, query, queryParams)

}
