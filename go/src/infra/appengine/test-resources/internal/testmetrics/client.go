// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testmetrics

import (
	"context"
	"fmt"
	"os"
	"strings"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"google.golang.org/api/iterator"

	"infra/appengine/test-resources/api"
)

// Client is used to fetch metrics from a given data source.
type Client struct {
	BqClient              *bigquery.Client
	updateDailySummarySql string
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

func (c *Client) ListTeams(ctx context.Context, req *api.ListTeamsRequest) (*api.ListTeamsResponse, error) {
	q := c.BqClient.Query(`
	SELECT DISTINCT team
	FROM chromium-test-resources.test_results.test_metrics
	WHERE date = @date AND team IS NOT NULL
	LIMIT @page_size OFFSET @page_token
	`)

	bqDate, err := civil.ParseDate(req.Date)
	if err != nil {
		return nil, err
	}

	q.Parameters = []bigquery.QueryParameter{
		{Name: "date", Value: bqDate},
		{Name: "page_size", Value: req.PageSize},
		{Name: "page_token", Value: req.PageToken},
	}

	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	type teamIdRow struct {
		TestId string `bigquery:"team"`
	}

	data := make([]string, it.TotalRows)
	for {
		var row teamIdRow
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		data = append(data, row.TestId)
	}
	response := &api.ListTeamsResponse{
		Teams: data,
	}
	return response, nil
}

func (c *Client) ListTests(ctx context.Context, req *api.ListTestsRequest) (*api.ListTestsResponse, error) {
	q := c.BqClient.Query(`
	SELECT DISTINCT test_id 
	FROM chromium-test-resources.test_results.test_metrics
	WHERE ("" = @team OR team = @team)
		AND STARTS_WITH(file_name, @directory)
		AND date = @date
	LIMIT @page_size OFFSET @page_token
	`)

	bqDate, err := civil.ParseDate(req.Date)
	if err != nil {
		return nil, err
	}

	q.Parameters = []bigquery.QueryParameter{
		{Name: "team", Value: req.Team},
		{Name: "directory", Value: req.Directory},
		{Name: "date", Value: bqDate},
		{Name: "page_size", Value: req.PageSize},
		{Name: "page_token", Value: req.PageToken},
	}

	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	type testIdRow struct {
		TestId string `bigquery:"test_id"`
	}
	data := make([]string, it.TotalRows)
	for {
		var row testIdRow
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		data = append(data, row.TestId)
	}
	response := &api.ListTestsResponse{
		TestId: data,
	}
	return response, nil
}

func (c *Client) GetTestMetrics(ctx context.Context, req *api.FetchTestMetricsRequest) (*api.FetchTestMetricsResponse, error) {
	statement := `
	SELECT
		date,
		test_id,
		variant_hash,
		test_name,
		file_name,
		test_suite,
		builder,
		team,
		@metrics
	FROM
		chromium-test-resources.test_results.test_metrics
	WHERE
		DATE(date) IN UNNEST(@dates)
		AND (test_id IN UNNEST(@test_ids))`

	q := c.BqClient.Query(statement)

	bqDates, err := bqToDateArray(req.Dates)
	if err != nil {
		return nil, err
	}

	q.Parameters = []bigquery.QueryParameter{
		{Name: "metrics", Value: strings.Join(req.Metrics, ",\n")},
		{Name: "dates", Value: bqDates},
		{Name: "test_ids", Value: req.TestIds},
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

		test_id := row.String("test_id")
		testMetricData, ok := data[test_id]
		if !ok {
			testMetricData = &api.TestDateMetricData{
				TestName: row.String("test_name"),
				FileName: row.String("file_name"),
			}
			data[test_id] = testMetricData
		}

		variant_hash := row.String("variant_hash")
		variantMetricData, ok := testMetricData.VariantsData[variant_hash]
		if !ok {
			variantMetricData = &api.TestVariantData{
				Suite:      row.String("test_suite"),
				Builder:    row.String("builder"),
				MetricData: make(map[string]*api.TestMetricsData),
			}
			testMetricData.VariantsData[variant_hash] = variantMetricData
		}

		date := row.String("date")
		for _, metric := range req.Metrics {
			dayMetricData, ok := variantMetricData.MetricData[date]
			if !ok {
				dayMetricData = &api.TestMetricsData{
					Data: make(map[string]float64),
				}
				variantMetricData.MetricData[date] = dayMetricData
			}
			dayMetricData.Data[metric] = row.Float64(metric)
		}
	}

	response := &api.FetchTestMetricsResponse{
		TestMetrics: data,
	}
	return response, err
}

// Initializes the testmetric client
func (c *Client) Init(project_id string) error {
	bytes, err := os.ReadFile("sql/update_test_metrics.sql")
	if err != nil {
		return err
	}
	c.updateDailySummarySql = fmt.Sprintf(string(bytes), project_id)
	return nil
}

// Updates the summary tables between the days in the provided
// UpdateMetricsTableRequest. All rollups (e.g. weekly/monthly) will be updated
// as well
func (c *Client) UpdateSummary(ctx context.Context, req *api.UpdateMetricsTableRequest) (*api.UpdateMetricsTableResponse, error) {
	fromDate, err := civil.ParseDate(req.FromDate)
	if err != nil {
		return nil, err
	}
	toDate, err := civil.ParseDate(req.ToDate)
	if err != nil {
		return nil, err
	}
	// toDate should be inclusive
	for date := fromDate; !toDate.Before(date); date = date.AddDays(1) {
		err := c.UpdateDateSummary(ctx, date)
		if err != nil {
			return nil, err
		}
	}
	return &api.UpdateMetricsTableResponse{}, nil
}

// Updates the summary tables for a single date. All rollups
// (e.g. weekly/monthly) will be updated as well
func (c *Client) UpdateDateSummary(ctx context.Context, date civil.Date) error {
	q := c.BqClient.Query(c.updateDailySummarySql)

	q.Parameters = []bigquery.QueryParameter{
		{Name: "run_date", Value: date},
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
