package main

import (
	"context"
	"log"
	"strings"

	"cloud.google.com/go/bigquery"

	"go.chromium.org/luci/common/errors"

	"google.golang.org/api/iterator"

	"infra/experimental/loganalysis/gcs"
)

const (
	ProjectID = "google.com:stainless-prod"
	BucketID  = "chromeos-test-logs"
)

// LogsInfo records all necessary logs related information that achieved using BigQuery
// and hope to be further utilized to get logs content in Cloud Storage.
type LogsInfo struct {
	LogsURL string
	Test    string
}

func main() {
	ctx := context.Background()
	logs, err := FindLogsToDownload(ctx, ProjectID)
	if err != nil {
		log.Fatalf("Error finding logs to download: %v", err)
	}
	for _, info := range logs {
		contents, err := DownloadLog(ctx, BucketID, info)
		if err != nil {
			log.Fatalf("Error downloading log contents: %v", err)
		}
		// TODO(sykq): save log contents to file (rather than printing them out)
		log.Println(string(contents))
	}
}

// FindLogsToDownload finds logs satisfying specific requirements in the specified project using BigQuery.
func FindLogsToDownload(ctx context.Context, projectID string) ([]LogsInfo, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	// Gets logs url and test name (with limited number for "FAIL" cases for test)
	// considering only task tests in the "tast.suite.TestCase" format in the "chromeos-test-logs" project to have the same path to the "log.txt" file.
	q := client.Query(`SELECT logs_url AS logsurl, test FROM ` + "`google.com:stainless-prod.stainless.tests20211213`" + ` WHERE status = "FAIL" AND  logs_url LIKE '/browse/chromeos-test-logs/%' AND test LIKE 'tast.%.%' LIMIT 50`)
	logs_iterator, err := q.Read(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "read logs information with bigquery").Err()
	}
	var logs []LogsInfo
	for {
		var info LogsInfo
		err := logs_iterator.Next(&info)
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

// DownloadLog downloads log contents based on the basic information of a log.
func DownloadLog(ctx context.Context, bucketID string, info LogsInfo) ([]byte, error) {
	contents, err := gcs.ReadFileContents(ctx, bucketID,
		strings.TrimPrefix(info.LogsURL, "/browse/"+bucketID+"/")+"/autoserv_test/tast/results/tests/"+info.Test[5:]+"/log.txt")
	if err != nil {
		return nil, errors.Annotate(err, "read log file contents").Err()
	}
	return contents, nil
}
