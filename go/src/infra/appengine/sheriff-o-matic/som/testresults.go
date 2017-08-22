// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"fmt"
	"infra/monitoring/messages"
	"time"

	"google.golang.org/api/iterator"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"golang.org/x/net/context"

	"cloud.google.com/go/bigquery"
)

const testResultsQuery = `
  SELECT
    build_number,
    t.actual,
    t.expected,
    master_name,
    builder_name,
    t.test_name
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

// getBuildersByMaster builds a map with master name keys and a list of builder names
// for each value.
//
// It returns the map and takes a slice of AlertedBuilders that need to be sorted based on their masters.
func getBuildersByMaster(builders []messages.AlertedBuilder) map[string][]string {
	buildersByMaster := map[string][]string{}
	for _, builder := range builders {
		buildersByMaster[builder.Master] = append(buildersByMaster[builder.Master], builder.Name)
	}
	return buildersByMaster
}

// isTestFaillure returns true/false based on whether the given Alert is for BuildFailure.
func isTestFailure(alert messages.Alert) bool {
	bf, ok := alert.Extension.(messages.BuildFailure)
	if ok {
		if bf.Reason.Kind() == "test" {
			return true
		}
	}
	return false
}

// makeQueryParameters builds and returns an array of bigqueryQuery Parameters
func makeQueryParameters(testName, masterName, builderName, stepName string) []bigquery.QueryParameter {
	return []bigquery.QueryParameter{
		{Name: "master", Value: masterName},
		{Name: "builder", Value: builderName},
		{Name: "step", Value: stepName},
		{Name: "testname", Value: testName},
	}
}

func getBQClient(c context.Context) (*bigquery.Client, error) {
	client, err := bigquery.NewClient(c, info.AppID(c))
	if err != nil {
		logging.Errorf(c, "err geting bigquery Client: %v", err)
		return nil, err
	}
	return client, nil
}

func getTestResults(ctx *router.Context, bqClient *bigquery.Client, startTime time.Time, test, master, builder, step string) ([]messages.Results, error) {
	c := ctx.Context

	// calculate the number of days passed for query's chrome_infra.test_results.last%ddays input
	diff := time.Now().Sub(startTime)
	daysAgo := int(diff.Hours() / 24)
	queryString := fmt.Sprintf(testResultsQuery, daysAgo)

	queryParams := makeQueryParameters(test, master, builder, step)

	allResults := make([]messages.Results, 0, 30)

	query := bqClient.Query(queryString)
	query.Parameters = queryParams

	it, err := query.Read(c)
	if err != nil {
		logging.Errorf(c, "error executing bigquery query: %v", err)
		return nil, err
	}
	for {
		var result messages.Results
		err := it.Next(&result)
		if err == iterator.Done {
			break
		}
		if err != nil {
			logging.Errorf(c, "error reading next bigquery row: %v", err)
			return nil, err
		}
		allResults = append(allResults, result)
	}
	return allResults, nil
}
