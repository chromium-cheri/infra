package main

import (
	"context"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"google.golang.org/api/iterator"

	"infra/experimental/loganalysis/gcs"
)

const (
	projectID         = "google.com:stainless-prod"
	bucketID          = "chromeos-test-logs"
	testsAddrPrefix   = projectID + ".stainless.tests"
	storagePathPrefix = "storage"
)

// LogsInfo summarises all necessary information of a test result's logs.
type LogsInfo struct {
	// LogsURL is the path to the test's logs in the Google Cloud Storage test logs bucket.
	LogsURL string
	// Test is the name of the test that was run.
	Test string
	// Board is the reference board design that the test device is based on.
	Board string
}

var (
	date   string
	status string
	limit  int
)

func init() {
	flag.StringVar(&date, "date", "20211230", "test taken date (in the 'yyyymmdd' format)")
	flag.StringVar(&status, "status", "FAIL", "status of tests for the downloaded logs (usually FAIL/GOOD)")
	flag.IntVar(&limit, "limit", 20, "limit number of the downloaded tests")
	flag.Parse()
}

func main() {
	ctx := context.Background()
	logs, err := FindLogsToDownload(ctx, projectID, date, status, limit)
	if err != nil {
		log.Fatalf("Error finding logs to download: %v", err)
	}
	for _, info := range logs {
		contents, err := gcs.ReadFileContents(ctx, bucketID, CreateObjectID(info))
		if err != nil {
			log.Fatalf("Error downloading log contents: %v", err)
		}
		err2 := SaveContentsToFile(storagePathPrefix, status, date, info, contents)
		if err2 != nil {
			log.Fatalf("Error saving log contents to a file: %v", err)
		}
	}
}

// SaveContentsToFile saves log contents to a local file with the storage path as the combination of attributes for a test.
// The storage path is in the "localStorageFolder/board/status" format.
// The file name is in the "testDate_testName.txt" format.
func SaveContentsToFile(pathPrefix string, status string, date string, info LogsInfo, contents []byte) error {
	path := filepath.Join(pathPrefix, info.Board, status)
	err := os.MkdirAll(path, os.ModePerm)
	if err != nil {
		return errors.Annotate(err, "create directory").Err()
	}
	f, err2 := os.Create(filepath.Join(path, date+"_"+info.Test+".txt"))
	if err2 != nil {
		return errors.Annotate(err2, "create local file").Err()
	}
	defer f.Close()
	_, err3 := f.Write(contents)
	if err3 != nil {
		return errors.Annotate(err3, "save contents to file").Err()
	}
	return nil
}

// FindLogsToDownload finds logs satisfying specific requirements in the specified project using BigQuery.
func FindLogsToDownload(ctx context.Context, projectID string, date string, status string, limit int) ([]LogsInfo, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	testsAddr := "`" + testsAddrPrefix + date + "`"
	// Gets logs url and test name (with the required attributes in the command arguments)
	// considering only task tests in the "tast.suite.TestCase" format in the "chromeos-test-logs" project to have the same path to the "log.txt" file.
	q := client.Query(`
			SELECT
				logs_url AS LogsURL,
				test AS Test
			FROM ` + testsAddr + `
			WHERE
				status = @status
				AND logs_url LIKE '/browse/chromeos-test-logs/%'
				AND test LIKE 'tast.%.%'
			LIMIT
				@limit
	`)
	q.Parameters = []bigquery.QueryParameter{
		{Name: "status", Value: status},
		{Name: "limit", Value: limit},
	}
	logsIterator, err := q.Read(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "read logs information with bigquery").Err()
	}
	var logs []LogsInfo
	for {
		var info LogsInfo
		err := logsIterator.Next(&info)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, errors.Annotate(err, "iterate logs").Err()
		}
		logs = append(logs, info)
	}
	return logs, nil
}

// CreateObjectID creates object ID for a log given its basic information.
// The object ID is used to download log contents.
func CreateObjectID(info LogsInfo) string {
	return strings.TrimPrefix(info.LogsURL, "/browse/"+bucketID+"/") + "/autoserv_test/tast/results/tests/" + info.Test[5:] + "/log.txt"
}
