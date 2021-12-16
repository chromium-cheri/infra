package gcs

import (
	"context"
	"io/ioutil"
	"log"

	"cloud.google.com/go/storage"
)

// Reads logs contents with a given bucket ID and an object ID.
func ReadFileContents(bucketID string, objID string) string {
	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	// Example of an object: "test-runner/prod/2021-12-12/0340bd1e-e9c8-464c-afa2-d968934c747a/autoserv_test/tast/results/tests/crostini.DisplayDensity.x11_bullseye_unstable/log.txt"
	// Format of "logs_url"/autoserv_test/tast/results/tests/"test"/logs.txt
	rc, err := client.Bucket(bucketID).Object(objID).NewReader(ctx)
	if err != nil {
		log.Fatalf("Failed to create reader: %v", err)
	}
	slurp, err := ioutil.ReadAll(rc)
	rc.Close()
	if err != nil {
		log.Fatalf("Failed to read file contents: %v", err)
	}
	return string(slurp)
}
