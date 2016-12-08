// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the reporter module.
package handlers

import (
	"net/http"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"

	"infra/tricium/service/common"
)

func init() {
	http.HandleFunc("/results", resultsPageHandler)
	http.HandleFunc("/reporter/queue-handler", queueHandler)
}

func resultsPageHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Read run state from datastore
	q := datastore.NewQuery("Run").Order("-Received").Limit(20)
	var runs []common.Run
	_, err := q.GetAll(ctx, &runs)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	common.ShowResultsPage(appengine.NewContext(r), w, runs)
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Parse reporter request.
	if err := r.ParseForm(); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	rr, err := common.ParseReporterRequest(r.Form)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	if rr.Kind == "request-received" {
		// TODO(emso): Add run entry for tracking and mark as received.
	}

	if rr.Kind == "workflow-launched" {
		// TODO(emso): Mark run as launched and add entries for worker tracking.
	}

	if rr.Kind == "worker-launched" {
		// TODO(emso): Mark worker as launched and add invocation details.
	}

	if rr.Kind == "worker-done" {
		// TODO(emso): Mark worker as done and add result details.
		// TODO(emso): Propagate done to enclosing workers, workflow and run if applicable.
	}
}
