// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the reporter module.
package handlers

import (
	"net/http"
	"strconv"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"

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
		log.Errorf(ctx, "Failed to show results page: %v", err)
		common.ReportServerError(w)
		return
	}
	common.ShowResultsPage(appengine.NewContext(r), w, runs)
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Get the Run entry from the key in the queue
	strID := r.FormValue("ID")
	id, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		log.Errorf(ctx, "Failed to parse run id: %v", err)
		common.ReportServerError(w)
		return
	}
	key := datastore.NewKey(ctx, "Run", "", id, nil)

	// TODO(emso): Also read progress and results from the queue

	run := new(common.Run)
	if err := datastore.Get(ctx, key, run); err != nil {
		log.Errorf(ctx, "Failed to get run entry from datastore: %v", err)
		common.ReportServerError(w)
		return
	}

	// TODO(emso): Process request (put progress/results in data store)

	// Register that this run is now done
	run.RunState = common.DONE
	if _, err := datastore.Put(ctx, key, run); err != nil {
		log.Errorf(ctx, "Failed to update run state: %v", err)
		common.ReportServerError(w)
		return
	}

	// TODO(emso): Check which reporter to reroute to, for now, enqueue a Gerrit reporter task

	// Enqueue Gerrit reporter task
	e := map[string][]string{
		"Name": {"Gerrit Reporter Task"},
		"ID":   {strID},
	}
	t := taskqueue.NewPOSTTask("/gerrit-reporter/queue-handler", e)
	if _, e := taskqueue.Add(ctx, t, "gerrit-reporter-queue"); e != nil {
		log.Errorf(ctx, "Failed to enqueue Gerrit reporter task: %v", err)
		common.ReportServerError(w)
		return
	}
}
