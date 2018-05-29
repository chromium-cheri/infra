// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package monitoring stores the reported JSON logs from depot_tools
// to a BigQuery table.
package monitoring

import (
	"fmt"
	"io"
	"net/http"

	"cloud.google.com/go/bigquery"
	"golang.org/x/net/context"
	"google.golang.org/appengine"
)

const (
	projectID string = "<SOMETHING>"
	datasetID string = "depot_tools"
	tableID   string = "logs"
)

func init() {
	http.HandleFunc("/should-upload", shouldUploadHandler)
	http.HandleFunc("/upload", uploadHandler)
}

func shouldUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/should-upload" {
		http.NotFound(w, r)
		return
	}
	// This app should be accessible only from Google IPs, so if we can
	// reach the app it means we should upload the data.
	fmt.Fprintf(w, "Success")
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/upload" {
		http.NotFound(w, r)
		return
	}
	// Create a new App Engine context from the request.
	ctx := appengine.NewContext(r)

	err := insert(ctx, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	fmt.Fprintf(w, "Success")
}

func insert(ctx context.Context, content io.Reader) error {
	bq, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return err
	}

	source := bigquery.NewReaderSource(content)
	source.SourceFormat = bigquery.JSON
	source.AutoDetect = true

	loader := bq.Dataset(datasetID).Table(tableID).LoaderFrom(source)
	loader.SchemaUpdateOptions = []string{"ALLOW_FIELD_ADDITION", "ALLOW_FIELD_RELAXATION"}

	job, err := loader.Run(ctx)
	if err != nil {
		return err
	}
	status, err := job.Wait(ctx)
	if err != nil {
		return err
	}
	return status.Err()
}
