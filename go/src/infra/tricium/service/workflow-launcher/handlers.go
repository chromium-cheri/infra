// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the workflow-launcher module.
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
	http.HandleFunc("/workflow-launcher/status", statusPageHandler)
	http.HandleFunc("/workflow-launcher/queue-handler", queueHandler)
}

func statusPageHandler(w http.ResponseWriter, r *http.Request) {
	// TODO(emso): Add workflow launcher stats
	d := map[string]interface{}{
		"Msg": "Status of the Workflow Launcher ...",
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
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
	run := new(common.Run)
	if err := datastore.Get(ctx, key, run); err != nil {
		log.Errorf(ctx, "Failed to get run entry from datastore: %v", err)
		common.ReportServerError(w)
		return
	}

	// TODO(emso): Process request (merge configs, compute workflow) and launch workflow

	// Register that this run is now launched
	run.RunState = common.LAUNCHED
	if _, err := datastore.Put(ctx, key, run); err != nil {
		log.Errorf(ctx, "Failed to update run state in datastore: %v, entity: %v", err, run)
		common.ReportServerError(w)
		return
	}

	// Enqueue workflow listener task
	e := map[string][]string{
		"Name": {"Workflow Listener Task"},
		"ID":   {strID},
	}
	t := taskqueue.NewPOSTTask("/workflow-listener/queue-handler", e)
	if _, e := taskqueue.Add(ctx, t, "workflow-listener-queue"); e != nil {
		log.Errorf(ctx, "Failed to enqueue workflow listener task: %v", err)
		common.ReportServerError(w)
		return
	}
}
