// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package monitoring stores the reported JSON logs from depot_tools
// to a BigQuery table.
package monitoring

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"

	"cloud.google.com/go/bigquery"
	"github.com/xeipuuv/gojsonschema"
	"golang.org/x/net/context"
	"google.golang.org/appengine"
)

const (
	projectID string = "cit-cli-metrics"
	datasetID string = "monitoring_logs"
	tableID   string = "depot_tools"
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
	// TRUSTED_IP_REQUEST=1 means the request is comming from a Googler.
	if r.Header.Get("X-AppEngine-Trusted-IP-Request") != "1" {
		http.Error(w, "Access Denied: You're not on corp.", http.StatusForbidden)
		return
	}
	fmt.Fprintf(w, "Success")
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/upload" {
		http.NotFound(w, r)
		return
	}
	if r.Header.Get("X-AppEngine-Trusted-IP-Request") != "1" {
		http.Error(w, "Access Denied: You're not on corp.", http.StatusForbidden)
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

func validateLogs(content io.Reader) ([]byte, error) {
	logs, err := ioutil.ReadAll(content)
	if err != nil {
		return logs, err
	}
	schema, err := ioutil.ReadFile("monitoring_logs_schema.json")
	if err != nil {
		return logs, err
	}
	schemaLoader := gojsonschema.NewStringLoader(string(schema[:]))
	documentLoader := gojsonschema.NewStringLoader(string(logs[:]))
	result, err := gojsonschema.Validate(schemaLoader, documentLoader)
	if err != nil {
		return logs, err
	}
	if !result.Valid() {
		errs := ""
		for _, err := range result.Errors() {
			errs += err.Description() + "\n"
		}
		return logs, errors.New(errs)
	}
	return logs, nil
}

func insert(ctx context.Context, content io.Reader) error {
	bq, err := bigquery.NewClient(ctx, projectID)
	if err != nil {
		return err
	}

	logs, err := validateLogs(content)
	if err != nil {
		return err
	}

	source := bigquery.NewReaderSource(bytes.NewReader(logs))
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
