// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package testmetrics

import (
	"context"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"go.chromium.org/luci/common/errors"

	"infra/appengine/chrome-test-health/api"
)

type fakeRdbResult struct {
	testId        string
	buildId       string
	variantHash   string
	expected      bool
	exonerated    bool
	partitionTime time.Time

	duration  float64
	filename  string
	repo      string
	name      string
	builder   string
	testSuite string
	platform  string
	component string
}

func defaultResult() *fakeRdbResult {
	tz, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return nil
	}
	// 2023-07-01 01:00 AM bay area
	partitionTime := time.Date(2023, 7, 1, 1, 0, 0, 0, tz)
	return &fakeRdbResult{
		testId:        "ninja://test_id",
		buildId:       "build-id",
		variantHash:   "variant_hash",
		expected:      true,
		exonerated:    false,
		partitionTime: partitionTime,
		component:     "component",
		duration:      1.0,
		builder:       "builder",
		testSuite:     "test_suite",
	}
}

func (f *fakeRdbResult) WithTestSuite(testSuite string) *fakeRdbResult {
	f.testSuite = testSuite
	return f
}

func (f *fakeRdbResult) WithBuilder(builder string) *fakeRdbResult {
	f.builder = builder
	return f
}

func (f *fakeRdbResult) AddTime(time time.Duration) *fakeRdbResult {
	f.partitionTime = f.partitionTime.Add(time)
	return f
}

func (f *fakeRdbResult) Failed() *fakeRdbResult {
	f.expected = false
	return f
}

func (f *fakeRdbResult) Duration(duration float64) *fakeRdbResult {
	f.duration = duration
	return f
}

func (f *fakeRdbResult) Save() (row map[string]bigquery.Value, insertID string, err error) {
	return map[string]bigquery.Value{
		// Required by the schema
		"exported": map[string]bigquery.Value{
			"id":    "123",
			"realm": "project:bucket",
		},
		"parent": map[string]bigquery.Value{
			"id": "123",
		},
		"test_id":        f.testId,
		"result_id":      "fake_result_id",
		"variant_hash":   f.variantHash,
		"expected":       f.expected,
		"status":         "status",
		"summary_html":   "<summary_html>",
		"exonerated":     f.exonerated,
		"partition_time": f.partitionTime,
		// Used from the schema
		"duration": f.duration,
		"test_metadata": map[string]bigquery.Value{
			"location": map[string]bigquery.Value{
				"file_name": f.filename,
				"repo":      f.repo,
			},
		},
		"name": f.name,
		"variant": []map[string]bigquery.Value{
			map[string]bigquery.Value{
				"key":   "builder",
				"value": f.builder,
			},
			map[string]bigquery.Value{
				"key":   "test_suite",
				"value": f.testSuite,
			},
		},
		"tags": []map[string]bigquery.Value{
			map[string]bigquery.Value{
				"key":   "target_platform",
				"value": f.platform,
			},
			map[string]bigquery.Value{
				"key":   "monorail_component",
				"value": f.component,
			},
		},
	}, "", nil
}

func IntegrationTest(ctx context.Context) error {
	project := "chrome-test-health-staging"
	rdbTable := "fake_chromium_rdb"
	dataSet := "test"

	bqClient, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return err
	}

	//if err := ensureTables(ctx, bqClient); err != nil {
	//	return err
	//}
	// Item implements the ValueSaver interface.
	results := []*fakeRdbResult{
		defaultResult().AddTime(-time.Hour * 2),
		defaultResult(),
		defaultResult().Failed(),
		defaultResult(),
		defaultResult().WithBuilder("different_builder"),
		defaultResult().AddTime(time.Hour * 24),
	}

	if err := createFakeRdb(ctx, bqClient, project, dataSet, rdbTable, results); err != nil {
		return err
	}

	client, err := setupClient(ctx, bqClient, dataSet, project)
	if err != nil {
		return err
	}
	client.UpdateSummary(ctx, civil.Date{Year: 2023, Month: 7, Day: 1}, civil.Date{Year: 2023, Month: 7, Day: 1})
	// TODO: check the summary tables
	resp, err := client.FetchMetrics(ctx,
		&api.FetchTestMetricsRequest{
			Components: []string{"component"},
			Dates:      []string{"2023-07-01"},
			Metrics:    []api.MetricType{api.MetricType_NUM_RUNS},
		},
	)

	dataPoint := resp.Tests[0].Metrics["2023-07-01"].Data[0]
	if dataPoint.MetricType != api.MetricType_NUM_RUNS {
		return errors.New("Incorrect metric type returned")
	}
	if dataPoint.MetricType != 3 {
		return errors.New("Bad number of runs returned")
	}
	return nil
}

func setupClient(ctx context.Context, bqClient *bigquery.Client, dataSet string, project string) (*Client, error) {
	var client = &Client{
		BqClient:         bqClient,
		ProjectId:        project,
		DataSet:          dataSet,
		ChromiumRdbTable: "chrome-test-health-staging.test.fake_chromium_rdb",
		ChromeRdbTable:   "chrome-test-health-staging.test.fake_chrome_rdb",
		AttemptsTable:    "chrome-test-health-staging.test.fake_attempts",
	}
	err := client.Init()
	if err != nil {
		return nil, err
	}
	return client, nil
}

func createFakeRdb(ctx context.Context, client *bigquery.Client, project string, dataSet string, rdbTable string, results []*fakeRdbResult) error {
	inserter := client.Dataset(dataSet).Table(rdbTable).Inserter()

	if err := inserter.Put(ctx, results); err != nil {
		return errors.Annotate(err, "failed to insert row").Err()
	}
	return nil
}

func getSchema(ctx context.Context, project string, dataset string, table string) (bigquery.Schema, error) {
	client, err := bigquery.NewClient(ctx, project)
	if err != nil {
		return nil, err
	}
	metadata, err := client.Dataset(dataset).Table(table).Metadata(ctx)
	if err != nil {
		return nil, err
	}
	return metadata.Schema, nil
}

func ensureTable(ctx context.Context, testDataset *bigquery.Dataset, fakeTableName string, project string, dataset string, tableName string) error {
	table := testDataset.Table(fakeTableName)
	if _, err := table.Metadata(ctx); err == nil {
		if err := table.Delete(ctx); err != nil {
			return err
		}
	}

	schema, err := getSchema(ctx, project, dataset, tableName)
	if err != nil {
		return err
	}

	if err := table.Create(ctx, &bigquery.TableMetadata{Schema: schema}); err != nil {
		return err
	}
	return nil
}

func ensureTables(ctx context.Context, client *bigquery.Client) error {
	datasets := client.Datasets(ctx)
	var testDataset *bigquery.Dataset
	for {
		dataset, err := datasets.Next()
		if err != nil {
			return err
		}
		if dataset.DatasetID == "test" {
			testDataset = dataset
			break
		}
	}
	if testDataset == nil {
		dataset := client.Dataset("test")
		if err := dataset.Create(ctx, &bigquery.DatasetMetadata{}); err != nil {
			return err
		}
	}

	err := ensureTable(ctx, testDataset, "fake_chromium_rdb", "chrome-luci-data", "chromium", "try_test_results")
	if err != nil {
		return err
	}
	ensureTable(ctx, testDataset, "fake_chrome_rdb", "chrome-luci-data", "chrome", "try_test_results")
	if err != nil {
		return err
	}
	ensureTable(ctx, testDataset, "fake_attempts", "commit-queue", "chromium", "attempts")
	if err != nil {
		return err
	}
	return nil
}
