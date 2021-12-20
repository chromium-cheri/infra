package main

import (
	"context"
	"fmt"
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
	for {
		var info LogsInfo
		err := logs.Next(&info)
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalf("Failed for iteration: %v", err)
		}
		if strings.HasPrefix(info.LogsURL, "/browse/"+BucketID+"/") &&
			// Experiments on "tast.%.%" format tests only at the current stage.
			strings.HasPrefix(info.Test, "tast.") && strings.Contains(info.Test[5:], ".") {
			// Prints logs contents.
			content, err := gcs.ReadFileContents(ctx, BucketID,
				strings.ReplaceAll(info.LogsURL, "/browse/"+BucketID+"/", "")+
					"/autoserv_test/tast/results/tests/"+info.Test[5:]+"/log.txt")
			if err != nil {
				log.Fatalf("Error reading logs file contents: %v", err)
			}
			fmt.Println(string(content))
		}
	}
}

// FindLogsToDownload finds logs satisfying specific requirements using BigQuery.
func FindLogsToDownload(ctx context.Context, projectID string) (*bigquery.RowIterator, error) {
	client, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return nil, errors.Annotate(err, "create client").Err()
	}
	// Gets logs url and test name for "FAIL" test (with limited number for tests).
	q := client.Query(`SELECT logs_url as LogsURL, test FROM ` + "`google.com:stainless-prod.stainless.tests20211213`" + ` WHERE status = "FAIL" LIMIT 50`)
	logs, err := q.Read(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "read logs information with bigquery").Err()
	}
	return logs, nil
}
