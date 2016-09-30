// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers to the workflow-listener module.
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
	http.HandleFunc("/workflow-listener/status", statusPageHandler)
	http.HandleFunc("/workflow-listener/queue-handler", queueHandler)
}

func statusPageHandler(w http.ResponseWriter, r *http.Request) {
	// TODO(emso): Add workflow listener stats
	d := map[string]interface{}{
		"Msg": "Status of the Workflow Listener ...",
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Get the Run entry from the key in the queue
	strID := r.FormValue("ID")
	id, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		log.Errorf(ctx, "Failed to parse id: %v", err)
		common.ReportServerError(w)
		return
	}
	key := datastore.NewKey(ctx, "Run", "", id, nil)
	var run common.Run
	if err := datastore.Get(ctx, key, &run); err != nil {
		log.Errorf(ctx, "Failed to get run entry from datastore: %v", err)
		common.ReportServerError(w)
		return
	}

	// TODO(emso): Process task (find LogDog streams to listen to) and listen to events.

	// Enqueue reporter task.
	e := map[string][]string{
		"Name": {"Reporter Event"},
		"ID":   {strID},
	}
	t := taskqueue.NewPOSTTask("/reporter/queue-handler", e)
	if _, err := taskqueue.Add(ctx, t, "reporter-queue"); err != nil {
		log.Errorf(ctx, "Failed to enqueue reporter task: %v", err)
		common.ReportServerError(w)
		return
	}
}
