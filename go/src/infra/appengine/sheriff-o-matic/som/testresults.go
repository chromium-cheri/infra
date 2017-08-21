// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"fmt"
	"infra/monitoring/messages"
	"time"

	"go.chromium.org/luci/server/router"
)

func getBuildersByMaster(builders []messages.AlertedBuilder) map[string][]string {
	buildersByMaster := map[string][]string{}
	for _, builder := range builders {
		buildersByMaster[builder.Master] = append(buildersByMaster[builder.Master], builder.Name)
	}
	return buildersByMaster
}

func isTestFailure(alert messages.Alert) bool {
	bf, ok := alert.Extension.(messages.BuildFailure)
	if ok {
		if bf.Reason.Kind() == "test" {
			return true
		}
	}
	return false
}

func makeQueryParameters(testName, masterName, builderName, stepName string) []*bigquery.QueryParameters {
	return []*bigquery.QueryParameters{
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

func attachTestResults(alert messages.Alert) messages.Alert {
	buildersByMaster := getBuildersByMaster(alert.Extension.Builders)

	testResults := make([]messages.AlertTestResults, len(alert.Extension.Reason.Raw.TestNames))
	for _, testName := range alert.Extension.Reason.Raw.TestNames {
		testResult := messages.AlertTestResults{TestName: testName}

		masterResults := make([]messages.MasterResults, len(buildersByMaster))
		for master, builders := range buildersByMaster {
			masterResult := messages.MasterResults{MasterName: master}

			builderResults := make([]messages.BuilderResults, len(builders))
			for _, builder := range builders {
				builderResult := messages.BuilderResults{BuilderName: builder}

				queryParams := makeQueryParameters(testName, master, builder, step)
				results := getTestResults(ctx, startTime, queryParams)
			}
		}
	}
}

func getTestResults(ctx *router.Context, startTime time.Time, queryParams []*bigquery.QueryParameter) ([]messages.Results, err) {
	c := ctx.Context
	diff := time.Now().sub(startTime)
	daysAgo := int(diff.Hours() / 24)
	query := fmt.Sprintf(testResultsQuery, daysAgo)
	rows, err := executeBQQuery(c, bq, query, queryParams)
	return getResultsFromBQRows(rows)
}

func getResultsFromBQRows([]*bigquery.TableRow) ([]messages.Results, err) {

}
