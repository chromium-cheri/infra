package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/common/errors"
	"google.golang.org/api/iterator"
)

type bqStabilityRow struct {
	TestId            string `bigquery:"test_id"`
	VariantHash       string `bigquery:"variant_hash"`
	SixMonthFailCount int64  `bigquery:"six_month_fail_count"`
	SixMonthRunCount  int64  `bigquery:"six_month_run_count"`
	OneMonthFailCount int64  `bigquery:"one_month_fail_count"`
	OneMonthRunCount  int64  `bigquery:"one_month_run_count"`
	OneWeekFailCount  int64  `bigquery:"one_week_fail_count"`
	OneWeekRunCount   int64  `bigquery:"one_week_run_count"`
	TestSuite         string `bigquery:"test_suite"`
	GitDistance       float64
	UseGitDistance    bool
	FileDistance      float64
	UseFileDistance   bool
}

// Uses ml_cli.py to make predictions. Passes the dataframes to the cli through
// a file to avoid command line argument limits
func fileInferMlModel(threadId int, rows []bqStabilityRow, savedModelDir string) ([]float64, error) {
	feature_file := filepath.Join("predictions", "PsFeatures_thread"+fmt.Sprint(threadId)+".csv")
	predictions_file := filepath.Join("predictions", "PsFeatures_thread"+fmt.Sprint(threadId)+"_predict.csv")
	err := os.MkdirAll("predictions", os.ModePerm)
	if err != nil {
		return nil, err
	}
	file, err := os.Create(feature_file)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	csvWriter := csv.NewWriter(file)

	csvData := [][]string{
		{"GitDistance", "FileDistance", "OneWeekFailCount", "OneWeekRunCount"},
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
			})
	}
	csvWriter.WriteAll(csvData)

	cmd := exec.Command("python3",
		"ml_cli.py",
		"predict",
		"--file",
		feature_file,
		"--output",
		predictions_file,
		"--model",
		savedModelDir,
	)

	buf := new(bytes.Buffer)
	cmd.Stdout = buf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		fmt.Print(err)
		fmt.Print(string(errBuf.String()))
		return nil, err
	}

	fileText, err := ioutil.ReadFile(predictions_file)
	lines := strings.Split(string(fileText), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	if len(rows) != len(lines) {
		fmt.Print("ML inference returned too many predictions\n")
		return nil, errors.New("ML inference returned too many predictions")
	}

	outDistances := make([]float64, len(rows))
	for i, line := range lines {

		distance, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, err
		}

		// "Distance" and "Failure" have reverse meaning on whether to run
		outDistances[i] = 1 - distance
	}
	return outDistances, nil
}

func inferMlModel(threadId int, rows []bqStabilityRow, savedModelDir string) ([]float64, error) {
	buffer := new(bytes.Buffer)
	csvWriter := csv.NewWriter(buffer)

	csvData := [][]string{
		{"GitDistance", "FileDistance", "OneWeekFailCount", "OneWeekRunCount"},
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
			})
		csvData = append(csvData,
			[]string{
				fmt.Sprintf("%v", row.GitDistance),
				fmt.Sprintf("%v", row.FileDistance),
				fmt.Sprintf("%v", row.OneWeekFailCount),
			})
	}
	csvWriter.WriteAll(csvData)

	cmd := exec.Command("python3",
		"ml_cli.py",
		"predict",
		"--input",
		buffer.String(),
		"--model",
		savedModelDir,
	)

	buf := new(bytes.Buffer)
	cmd.Stdout = buf
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		fmt.Print(err)
		fmt.Print(string(errBuf.String()))
		return nil, err
	}

	lines := strings.Split(buf.String(), "\n")
	lines = lines[:len(lines)-1]

	if len(rows) != len(lines) {
		fmt.Print("ML inference returned too many predictions\n")
		return nil, errors.New("ML inference returned too many predictions")
	}

	outDistances := make([]float64, len(rows))
	for i, line := range lines {

		distance, err := strconv.ParseFloat(line, 64)
		if err != nil {
			return nil, err
		}

		outDistances[i] = distance
	}
	return outDistances, nil
}

func getFileToStabilityRowsMap(ctx context.Context, bqClient *bigquery.Client, builder string, testSuite string) (map[string][]bqStabilityRow, error) {
	testStability, err := queryStability(ctx, bqClient, builder, testSuite)

	if err != nil {
		return nil, err
	}

	testStabilityMap := make(map[string][]bqStabilityRow)
	for _, row := range testStability {
		testStabilityMap[row.TestId] = append(testStabilityMap[row.TestId], row)
	}
	return testStabilityMap, err
}

func getTestIdToStabilityRowMap(ctx context.Context, bqClient *bigquery.Client, builder string, testSuite string) (map[string]bqStabilityRow, error) {
	testStability, err := queryStability(ctx, bqClient, builder, testSuite)

	if err != nil {
		return nil, err
	}

	testStabilityMap := make(map[string]bqStabilityRow)
	for _, row := range testStability {
		testStabilityMap[row.TestId] = row
	}
	return testStabilityMap, err
}

func queryStability(ctx context.Context, bqClient *bigquery.Client, builder string, testSuite string) ([]bqStabilityRow, error) {
	q := bqClient.Query(stabilityQuery)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "testSuite", Value: testSuite},
		{Name: "builder", Value: builder},
	}

	fmt.Printf("Querying for entries\n")
	it, err := q.Read(ctx)
	if err != nil {
		return nil, err
	}

	rows := []bqStabilityRow{}
	row := &bqStabilityRow{}
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Read the next row.
		switch err := it.Next(row); {
		case err == iterator.Done:
			return rows, ctx.Err()
		case err != nil:
			return nil, err
		}

		rows = append(rows, *row)
	}
}

//TODO(sshrimp): Reduce the length and fields collected for this based on
const stabilityQuery = `
SELECT
    ds.test_id test_id,
    ds.variant_hash variant_hash,
    ANY_VALUE(SUBSTR((SELECT v FROM ds.testVariant.variant v WHERE v LIKE 'builder:%'), 9)) as builder,
    ANY_VALUE(SUBSTR((SELECT v FROM ds.testVariant.variant v WHERE v LIKE 'test_suite:%'), 12)) as test_suite,
    SUM(ARRAY_LENGTH(ds.patchsets_with_failures)) six_month_fail_count,
    SUM(ds.run_count) six_month_run_count,
    SUM(IF(day > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY), ARRAY_LENGTH(ds.patchsets_with_failures), 0)) one_month_fail_count,
    SUM(IF(day > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY), ds.run_count, 0)) one_month_run_count,
    SUM(IF(day > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY), ARRAY_LENGTH(ds.patchsets_with_failures), 0)) one_week_fail_count,
    SUM(IF(day > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY), ds.run_count, 0)) one_week_run_count,
FROM
    chrome-trooper-analytics.test_results.daily_summary ds
WHERE
    ds.day > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 180 DAY)
GROUP BY 
    ds.test_id, ds.variant_hash
HAVING 
	(@testSuite = "" OR test_suite = @testSuite)
    AND (@builder = "" OR builder = @builder)
    AND six_month_run_count IS NOT NULL
    AND six_month_run_count > 0
`
