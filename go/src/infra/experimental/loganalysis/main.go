package main

import (
	"context"
	"fmt"
	"infra/experimental/loganalysis/gcs"
	"log"
	"strings"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
)

const (
	ProjectID = "google.com:stainless-prod"
	BucketID  = "chromeos-test-logs"
)

func main() {
	ctx := context.Background()
	client, err := bigquery.NewClient(ctx, ProjectID)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	// Gets logs url and test name for "FAIL" test (with limited number for tests).
	q := client.Query(`SELECT logs_url, test FROM ` + "`google.com:stainless-prod.stainless.tests20211213`" +
		` WHERE status = "FAIL" LIMIT 50`)
	it, err := q.Read(ctx)
	if err != nil {
		log.Fatalf("Failed to read from query: %v", err)
	}
	// LogsInfo records all necessary logs related information that achieved using BigQuery
	// and hope to be further utilized to get logs content in Cloud Storage.
	type LogsInfo struct {
		Logs_URL string
		Test     string
	}
	for {
		var logs LogsInfo
		err := it.Next(&logs)
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Fatalf("Failed for iteration: %v", err)
		}
		// Checks logs contents for the specified bucket ID only.
		if strings.HasPrefix(logs.Logs_URL, "/browse/"+BucketID+"/") &&
			// Experiments on "tast.%.%" format tests only at the current stage.
			strings.HasPrefix(logs.Test, "tast.") && strings.Contains(logs.Test[5:], ".") {
			fmt.Println(logs)
			// Prints logs contents.
			fmt.Println(gcs.ReadFileContents(BucketID,
				strings.ReplaceAll(logs.Logs_URL, "/browse/"+BucketID+"/", "")+
					"/autoserv_test/tast/results/tests/"+logs.Test[5:]+"/log.txt"))
		}
	}
}
