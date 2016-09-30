// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the default module.
package handlers

import (
	"net/http"
	"strconv"
	"time"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"

	"infra/tricium/service/common"
)

func init() {
	http.HandleFunc("/", landingPageHandler)
	http.HandleFunc("/analyze", analyzeHandler)
	http.HandleFunc("/queue-handler", queueHandler)
}

func landingPageHandler(w http.ResponseWriter, r *http.Request) {
	d := map[string]interface{}{
		"Msg":             "This service is under construction ...",
		"ShowRequestForm": true,
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)
	t := taskqueue.NewPOSTTask("/queue-handler", map[string][]string{"name": {"Analyze Request"}})
	if _, err := taskqueue.Add(ctx, t, "service-queue"); err != nil {
		log.Errorf(ctx, "Failed to show analyze page: %v", err)
		http.Error(w, "An error occured. We are working on it.", http.StatusInternalServerError)
		return
	}
	d := map[string]interface{}{
		"Msg": "Dummy analysis request sent.",
	}
	common.ShowBasePage(appengine.NewContext(r), w, d)
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Get run id
	id, err := common.CreateNextRunID(r)
	if err != nil {
		log.Errorf(ctx, "Failed to create run id: %v", err)
		common.ReportServerError(w)
		return
	}

	// Add to datastore for tracking
	key := datastore.NewKey(ctx, "Run", "", id, nil)
	run := &common.Run{
		ID:       id,
		Received: time.Now(),
		RunKind:  common.TEST,
		RunState: common.RECEIVED,
	}
	if _, err := datastore.Put(ctx, key, run); err != nil {
		log.Errorf(ctx, "Failed to add run entry to datastore: %v", err)
		common.ReportServerError(w)
		return
	}

	// Pass on to the workflow launcher
	e := map[string][]string{
		"Name": {"Workflow Launcher Task"},
		"ID":   {strconv.FormatInt(id, 10)},
	}
	t := taskqueue.NewPOSTTask("/workflow-launcher/queue-handler", e)
	if _, err := taskqueue.Add(ctx, t, "workflow-launcher-queue"); err != nil {
		log.Errorf(ctx, "Failed to enqueue workflow launcher task: %v", err)
		common.ReportServerError(w)
		return
	}
}
