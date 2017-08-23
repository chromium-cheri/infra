// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package som

import (
	"fmt"
	"infra/monitoring/messages"
	"time"

	"golang.org/x/net/context"

	"google.golang.org/api/iterator"

	"go.chromium.org/gae/service/info"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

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
    master_name = %s
  AND
    builder_name = %s
  AND
    step_name = %s
  AND
    t.test_name = %s
  ORDER BY
    usec_since_epoch DESC
  LIMIT 30
`

type bqClient interface {
	Query(string) bqQuery
}

type bqQuery interface {
	Read(context.Context) (bqIterator, error)
}

type bqIterator interface {
	Next(*messages.Results) error
}

// getBQClient returns a bigquery Client for accessing bigquery tables.
// on error it return (nil, err)
func getBQClient(c context.Context) (*bigquery.Client, error) {
	client, err := bigquery.NewClient(c, info.AppID(c))
	if err != nil {
		logging.Errorf(c, "err geting bigquery Client: %v", err)
		return nil, err
	}
	return client, nil
}

// getTestResultsQuery formats and returns a query string for bigquery, using
// the given arguments to customize the testResultsQuery template.
func getTestResultsQuery(startTime time.Time, master, builder, step, test string) string {
	diff := time.Now().Sub(startTime)
	daysAgo := int(diff.Hours() / 24)
	return fmt.Sprintf(testResultsQuery, daysAgo, master, builder, step, test)
}

// getTestResults builds, executes, and reads a bigquery query. The query result's rows are used
// to populate a slice of messages.Results
//
// On success it returns (messages.Results, nil) on error it returns (nil, err)
func getTestResults(ctx *router.Context, bqClient bqClient, startTime time.Time, test, master, builder, step string) ([]messages.Results, error) {
	c := ctx.Context

	allResults := make([]messages.Results, 0, 30)

	// create query
	queryString := getTestResultsQuery(startTime, master, builder, step, test)
	query := bqClient.Query(queryString)

	// execute query and read results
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
