// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/api/iterator"
	"google.golang.org/protobuf/encoding/protojson"

	"infra/rts/cmd/rts-ml-chromium/proto"
)

var mlCli string = "ml_cli_logit.py"

// A single test's stability for a day (Timestamp) including its identify
// information
type bqStabilityRow struct {
	TestId      string    `bigquery:"test_id"`
	VariantHash string    `bigquery:"variant_hash"`
	Stability   stability `bigquery:"stability"`
	Builder     string    `bigquery:"builder"`
	TestSuite   string    `bigquery:"test_suite"`
	Timestamp   time.Time `bigquery:"day"`
}

// The stability information for a single test on a single day
type stability struct {
	SixMonthFailCount int64 `bigquery:"six_month_fail_count"`
	SixMonthRunCount  int64 `bigquery:"six_month_run_count"`
	OneMonthFailCount int64 `bigquery:"one_month_fail_count"`
	OneMonthRunCount  int64 `bigquery:"one_month_run_count"`
	OneWeekFailCount  int64 `bigquery:"one_week_fail_count"`
	OneWeekRunCount   int64 `bigquery:"one_week_run_count"`
}

// A single example that the model will make a prediction against
type mlExample struct {
	TestId            string
	TestSuite         string
	SixMonthFailCount int64
	SixMonthRunCount  int64
	OneMonthFailCount int64
	OneMonthRunCount  int64
	OneWeekFailCount  int64
	OneWeekRunCount   int64
	GitDistance       float64
	UseGitDistance    bool
	FileDistance      float64
	UseFileDistance   bool
}

// Convert the stability information into an mlExample for the ML model
func (r bqStabilityRow) mlExample() *mlExample {
	return &mlExample{
		TestId:            r.TestId,
		TestSuite:         r.TestSuite,
		SixMonthFailCount: r.Stability.SixMonthFailCount,
		SixMonthRunCount:  r.Stability.SixMonthRunCount,
		OneMonthFailCount: r.Stability.OneMonthFailCount,
		OneMonthRunCount:  r.Stability.OneMonthRunCount,
		OneWeekFailCount:  r.Stability.OneWeekFailCount,
		OneWeekRunCount:   r.Stability.OneWeekRunCount,
		GitDistance:       0,
		UseGitDistance:    false,
		FileDistance:      0,
		UseFileDistance:   false,
	}
}

// Trains a model by calling the cli with the provided file
func trainMlModel(ctx context.Context, trainingDataFile string, modelDir string) error {
	cmd := exec.Command("vpython3",
		filepath.Join(modelDir, mlCli),
		"train",
		"--train-data",
		trainingDataFile,
		"--output",
		filepath.Join(modelDir, "saved_model"),
	)

	var stdoutBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf

	err := cmd.Run()

	if err != nil {
		logging.Infof(ctx, "stdout from cli:\n", string(stdoutBuf.String()))
		logging.Infof(ctx, "stderr from cli:\n", string(errBuf.String()))
		return err
	}

	return nil
}

// Uses the ml cli to make predictions. Passes the dataframes to the cli through
// a file to avoid command line argument limits
func fileInferMlModel(ctx context.Context, rows []*mlExample, modelDir string) ([]float64, error) {
	predictions_dir, err := filepath.Abs("predictions")
	if err != nil {
		return nil, err
	}

	err = os.MkdirAll(predictions_dir, os.ModePerm)
	if err != nil {
		return nil, err
	}

	featuresFile, err := ioutil.TempFile(predictions_dir, "PsFeatures_thread*.csv")
	if err != nil {
		return nil, err
	}

	featureFileName, err := filepath.Abs(featuresFile.Name())
	if err != nil {
		return nil, err
	}
	defer os.Remove(featureFileName)

	predictionsFileName, err := filepath.Abs(strings.Replace(featureFileName, ".csv", "_predict.csv", -1))
	if err != nil {
		return nil, err
	}

	csvWriter := csv.NewWriter(featuresFile)

	csvData := [][]string{{
		"GitDistance",
		"FileDistance",
		"OneWeekFailCount",
		"OneWeekRunCount",
		"OneMonthFailCount",
		"OneMonthRunCount",
		"SixMonthFailCount",
		"SixMonthRunCount"},
	}

	for _, row := range rows {
		gitDistance := ""
		if row.UseGitDistance {
			gitDistance = fmt.Sprintf("%v", row.GitDistance)
		}
		fileDistance := ""
		if row.UseFileDistance {
			fileDistance = fmt.Sprintf("%v", row.FileDistance)
		}
		csvData = append(csvData,
			[]string{
				gitDistance,
				fileDistance,
				fmt.Sprintf("%v", row.OneWeekFailCount),
				fmt.Sprintf("%v", row.OneWeekRunCount),
				fmt.Sprintf("%v", row.OneMonthFailCount),
				fmt.Sprintf("%v", row.OneMonthRunCount),
				fmt.Sprintf("%v", row.SixMonthFailCount),
				fmt.Sprintf("%v", row.SixMonthRunCount),
			})
	}
	csvWriter.WriteAll(csvData)

	cmd := exec.Command("vpython3",
		filepath.Join(modelDir, mlCli),
		"predict",
		"--file",
		featureFileName,
		"--output",
		predictionsFileName,
		"--model",
		filepath.Join(modelDir, "saved_model"),
	)
	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	err = cmd.Run()

	if err != nil {
		logging.Infof(ctx, "stdout from cli:\n", outBuf.String())
		logging.Infof(ctx, "stderr from cli:\n", errBuf.String())
		return nil, err
	}

	fileText, err := ioutil.ReadFile(predictionsFileName)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(fileText)), "\n")

	if len(rows) != len(lines) {
		logging.Infof(ctx, "ML inference returned too many predictions\n")
		return nil, errors.New("ML inference returned too many predictions")
	}

	outDistances := make([]float64, len(rows))
	for i, line := range lines {

		distance, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, errors.Annotate(err, "failed to parse a prediction from %q", line).Err()
		}

		// "Distance" and "Failure" have reverse meaning on whether to run
		outDistances[i] = 1. - distance
	}
	return outDistances, nil
}

type stabilityMapKey struct {
	date   time.Time
	testID string
}

// Returns the test fail rates as they were between the provided time period
// as a map of the day
func getTestIdToStabilityRowMap(ctx context.Context, bqClient *bigquery.Client, builder string, testSuite string, start time.Time, stop time.Time) (map[stabilityMapKey]*mlExample, error) {
	testStabilityMap := make(map[stabilityMapKey]*mlExample)

	err := queryStability(ctx, bqClient, builder, testSuite, start, stop, func(row *bqStabilityRow) {
		key := stabilityMapKey{date: row.Timestamp, testID: row.TestId}
		testStabilityMap[key] = row.mlExample()
	})
	if err != nil {
		return nil, err
	}

	return testStabilityMap, err
}

// Get the historic stability for the given time range
func queryStability(ctx context.Context, bqClient *bigquery.Client, builder string, testSuite string, startTime time.Time, endTime time.Time, visitor func(*bqStabilityRow)) error {
	q := bqClient.Query(evalStabilityQuery)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "start_day", Value: startTime},
		{Name: "end_day", Value: endTime},
		{Name: "query_builder", Value: builder},
		{Name: "query_test_suite", Value: testSuite},
	}

	it, err := q.Read(ctx)
	if err != nil {
		return err
	}

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Read the next row.
		row := &bqStabilityRow{}
		switch err := it.Next(row); {
		case err == iterator.Done:
			return ctx.Err()
		case err != nil:
			return err
		}
		visitor(row)
	}
}

// ReadCurrentStability reads TestStability written by writeTestFilesFrom().
func ReadCurrentStability(r io.Reader, callback func(*proto.TestStability) error) error {
	scan := bufio.NewScanner(r)
	line := 0
	scan.Buffer(nil, 1e7) // 10 MB.
	for scan.Scan() {
		line++
		testStability := &proto.TestStability{}
		if err := protojson.Unmarshal(scan.Bytes(), testStability); err != nil {
			errors.Annotate(err, "failed to parse current stability at line %d", line).Err()
			return err
		}
		if err := callback(testStability); err != nil {
			return err
		}
	}
	return scan.Err()
}

// WriteCurrentStability writes TestStability protobuf messages to w in JSON Lines format.
func WriteCurrentStability(ctx context.Context, builder string, testSuite string, bqClient *bigquery.Client, w io.Writer) error {
	// Grab all tests in the past 1 week.
	q := bqClient.Query(`
	WITH
	extracted_variant AS (
		SELECT
			test_id,
			test_name,
			IFNULL(SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'builder:%'), 9), "") as builder,
			IFNULL(SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'test_suite:%'), 12), "") as test_suite,
			variant_hash,
			stability,
			day,
		FROM chrome-trooper-analytics.test_results.daily_summary_temp ds
		WHERE day > DATE_SUB(CURRENT_DATE(), INTERVAL 30 DAY)
	)
	SELECT
		test_id AS TestId,
		ANY_VALUE(test_name) AS TestName,
		ANY_VALUE(builder) AS Builder,
		ANY_VALUE(test_suite) AS TestSuite,
		ARRAY_AGG(stability ORDER BY day DESC)[OFFSET(0)] AS Stability,
	FROM extracted_variant
	GROUP BY test_id, variant_hash
	`)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "query_builder", Value: builder},
		{Name: "query_test_suite", Value: testSuite},
	}

	it, err := q.Read(ctx)
	if err != nil {
		return err
	}
	return writeStabilityFrom(ctx, w, it.Next)
}

func writeStabilityFrom(ctx context.Context, w io.Writer, source func(dest interface{}) error) error {
	test := &proto.TestStability{}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// Read the next row.
		switch err := source(test); {
		case err == iterator.Done:
			return ctx.Err()
		case err != nil:
			return err
		}

		jsonBytes, err := protojson.Marshal(test)
		if err != nil {
			return err
		}
		if _, err := w.Write(jsonBytes); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
}

const evalStabilityQuery = `
-- Collect unique test variants and the stability info for that test over the requested days.
-- For analyzing historical data, we have the benefit of knowing the test did run so we don't
-- need to fill in gaps.
SELECT
	TIMESTAMP(ds.day) day,
	ds.test_id test_id,
	ds.variant_hash variant_hash,
	SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'builder:%'), 9) as builder,
	SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'test_suite:%'), 12) as test_suite,
	stability,
FROM chrome-trooper-analytics.test_results.daily_summary_temp ds
WHERE
	ds.day BETWEEN DATE(@start_day) AND DATE(@end_day)
	AND ("" = @query_test_suite OR SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'test_suite:%'), 12) = @query_test_suite)
	AND ("" = @query_builder OR SUBSTR((SELECT v FROM ds.variant.variant v WHERE v LIKE 'builder:%'), 9) = @query_builder)
`
