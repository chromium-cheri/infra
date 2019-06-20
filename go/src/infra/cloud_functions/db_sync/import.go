package sync

import (
	"context"
	"log"
	"strings"

	"infra/cloud_functions/db_sync/internal/sql"
)

// GCSEvent represents a GCS event.
// Only objects suffixed with ".sql.gz" will start an import.
type GCSEvent struct {
	Bucket string `json:"bucket"`
	Name   string `json:"name"`
}

// Import imports an entire SQL databse from GCS.
//
// Import is triggered by a GCS event.
//
// Import is configured via the following environment variables:
//  - GCP_PROJECT: The GCP project containing the SQL instance to import to.
//  - SQL_INSTANCE: The SQL instance to import to.
func Import(ctx context.Context, e GCSEvent) error {
	if !strings.HasSuffix(e.Name, ".sql.gz") {
		log.Printf("Not importing %s/%s", e.Bucket, e.Name)
		return nil
	}

	log.Printf("Importing from %s/%s", e.Bucket, e.Name)

	id, state, err := sql.Import(ctx, client, sql.ImportRequest{
		Bucket:   e.Bucket,
		Filename: e.Name,
		Instance: sqlInstance,
		Project:  gcpProject,
	})

	log.Printf("Operation %q finished, with a last known state of %q", id, state)

	return err
}
