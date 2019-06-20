package sync

import (
	"context"
	"log"
	"net/http"
	"os"

	"golang.org/x/oauth2/google"
)

var (
	client                             *http.Client
	gcpProject, gcsBucket, sqlInstance string
	masterData                         string
)

func init() {
	gcsBucket, gcpProject, sqlInstance = os.Getenv("GCS_BUCKET"), os.Getenv("GCP_PROJECT"), os.Getenv("SQL_INSTANCE")
	masterData = os.Getenv("MASTER_DATA")

	var err error

	client, err = google.DefaultClient(context.Background(),
		"https://www.googleapis.com/auth/cloud-platform",
		"https://www.googleapis.com/auth/sqlservice.admin",
	)
	if err != nil {
		log.Fatal(err)
	}
}
