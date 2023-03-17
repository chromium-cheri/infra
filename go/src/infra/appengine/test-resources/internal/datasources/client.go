// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datasources

import (
	"context"
	"io/ioutil"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
)

// Client is used to fetch metrics from a given data source.
type Client struct {
	Client *bigquery.Client
}

func bqToDateArray(dates []string) ([]civil.Date, error) {
	ret := make([]civil.Date, len(dates))
	for i, date := range dates {
		d, err := civil.ParseDate(date)
		if err != nil {
			return nil, err
		}
		ret[i] = d
	}
	return ret, nil
}

func (c *Client) Update(ctx context.Context, dates []string) error {
	bytes, err := ioutil.ReadFile("sql/update_test_metrics.sql")
	if err != nil {
		return err
	}

	q := c.Client.Query(string(bytes))

	bqDates, err := bqToDateArray(dates)
	if err != nil {
		return err
	}

	q.Parameters = []bigquery.QueryParameter{
		{Name: "dates", Value: bqDates},
	}

	job, err := q.Run(ctx)
	if err != nil {
		return err
	}

	job_status, err := job.Wait(ctx)
	if err != nil {
		return err
	}
	if err := job_status.Err(); err != nil {
		return err
	}

	return err
}
