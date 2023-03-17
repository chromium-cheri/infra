// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datasources

import (
	"context"
	"io/ioutil"
	"strings"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/iterator"

	"infra/appengine/test-resources/api"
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

func (c *Client) GetMetrics(ctx context.Context, req *api.FetchTestMetricsRequest) (*api.FetchMetricsResponse, error) {
	bytes, err := ioutil.ReadFile("sql/fetch_test_metrics.sql")
	if err != nil {
		return nil, err
	}

	q := c.Client.Query(string(bytes))

	bqDates, err := bqToDateArray(req.Dates)
	if err != nil {
		return nil, err
	}

	q.Parameters = []bigquery.QueryParameter{
		{Name: "metrics", Value: strings.Join(req.Metrics, ",\n")},
		{Name: "dates", Value: bqDates},
		{Name: "team", Value: req.FilterOptions.Team},
		{Name: "page_size", Value: req.PageSize},
		{Name: "page_token", Value: req.PageToken},
	}

	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	data := make(map[string]*api.TestDateMetricData)
	for {
		var row rowLoader
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}

		testMetricData, ok := data[row.String("test_id")]
		if !ok {
			// TODO: we don't need to query these columns if the request doesn't need them
			testMetricData = &api.TestDateMetricData{
				TestName:   row.String("test_name"),
				FileName:   row.String("file_name"),
				Suite:      row.String("test_suite"),
				MetricData: make(map[string]*api.TestMetricsData),
			}
			data[row.String("test_id")] = testMetricData
		}

		for _, metric := range req.Metrics {
			date := row.String("date")
			dayMetricData, ok := testMetricData.MetricData[date]
			if !ok {
				dayMetricData = &api.TestMetricsData{
					Data: make(map[string]float64),
				}
				testMetricData.MetricData[date] = dayMetricData
			}
			dayMetricData.Data[metric] = row.Float64(metric)
		}

	}

	response := &api.FetchMetricsResponse{
		TestMetrics: data,
	}
	return response, err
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
