// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"fmt"
	"infra/monitoring/messages"
	"time"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"golang.org/x/net/context"

	bigquery "google.golang.org/api/bigquery/v2"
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
func makeQueryParameters(testName, masterName, builderName, stepName string) []bigquery.QueryParameters {
	return []bigquery.QueryParameters{
		{
			Name:           "master",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: masterName},
		}, {
			Name:           "builder",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: builderName},
		}, {
			Name:           "step",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: stepName},
		}, {
			Name:           "testname",
			ParameterType:  &bigquery.QueryParameterType{Type: STRING},
			ParameterValue: &bigquery.QueryParameterValue{Value: testName},
		},
	}
}

func getBQClient(c *context.Context) (*bigquery.Client, error) {
	client, err := bigquery.NewClient(c, info.AppID(c))
	if err != nil {
		logging.Errorf(c, "err geting bigquery Client: %v", err)
		return err
	}
	return client, nil
}

func getTestResults(ctx *router.Context, startTime time.Time, test, master, builder, step string) ([]messages.results, error) {
	c := ctx.Context

	// calculate the number of days passed for query's chrome_infra.test_results.last%ddays input
	diff := time.Now().sub(startTime)
	daysAgo := int(diff.Hours() / 24)
	queryString := fmt.Sprintf(testResultsQuery, daysAgo)

	queryParams := makeQueryParameters(test, master, builder, step)

	results := make([]messages.results, 0, 30)

	bqClient, err := getBQClient(ctx, bqClient.Query)
	if err != nil {
		return nil, err
	}
	query := bqClient.Query(queryString)
	query.Parameters = queryParams

	iterator, err := query.Read(c)
	if err != nil {
		logging.Errorf(c, "error executing bigquery query: %v", err)
		return nil, err
	}
	for {
		var result messages.Results
		err := iterator.Next(&result)
		if err == iterator.Done {
			break
		}
		if err != nil {
			logging.Errorf(c, "error reading next bigquery row: %v", err)
			return nil, err
		}
		results = append(allResults, result)
	}
	return results, nil
}
