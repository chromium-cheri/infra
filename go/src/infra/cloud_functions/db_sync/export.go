package sync

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"infra/cloud_functions/db_sync/internal/sql"
)

// PubSubMessage represents a Pub/Sub message.
// The message itself is unimportant, and is not used by Export.
type PubSubMessage struct {
	Data []byte `json:"data"`
}

// Export exports an entire SQL database to GCS.
//
// Export is triggered by Pub/Sub messages.
//
// Export is configured via the following (required) environment variables:
//  - GCP_PROJECT:  The GCP project containing the SQL instance to export from.
//  - GCS_BUCKET:   The GCS bucket where the export is to be stored.
//  - SQL_INSTANCE: The SQL instance to export from.
//
// The following environment variables are optional:
//  - MASTER_DATA: Include SQL statement(s) required to set up replication.
//
// The resulting filename will be the number of seconds since epoch, with a
// suffix of ".sql.gz".
func Export(ctx context.Context, _ PubSubMessage) error {
	filename := strconv.FormatInt(time.Now().Unix(), 10) + ".sql.gz"

	log.Printf("Exporting to %s/%s", gcsBucket, filename)

	id, state, err := sql.Export(ctx, client, sql.ExportRequest{
		// Required.
		Bucket:   gcsBucket,
		Filename: filename,
		Instance: sqlInstance,
		Project:  gcpProject,

		// Optional.
		MasterData: func() bool {
			if strings.ToUpper(masterData) == "TRUE" {
				return true
			}
			return false
		}(),
	})

	log.Printf("Operation %q finished, with a last known state of %q", id, state)

	return err
}
