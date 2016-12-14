// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the default (service) module.
package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-querystring/query"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"

	"infra/tricium/service/common"
	"infra/tricium/service/common/pipeline"
	"infra/tricium/service/common/track"
)

func init() {
	http.HandleFunc("/", landingPageHandler)
	http.HandleFunc("/analyze", analyzeHandler)
	http.HandleFunc("/queue", queueHandler)
}

func landingPageHandler(w http.ResponseWriter, r *http.Request) {
	common.ShowBasePage(appengine.NewContext(r), w, "This service is under construction.")
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	r.ParseForm()
	log.Infof(ctx, "Raw analyze request: %v", r.Form)

	// Verify form values.
	project := r.FormValue("Project")
	ref := r.FormValue("GitRef")
	files := strings.Split(r.FormValue("Files"), ",")
	if project == "" || ref == "" || len(files) == 0 {
		common.ReportServerError(ctx, w, fmt.Errorf("missing required information"))
		return
	}

	// Add to the service queue.
	sr := pipeline.ServiceRequest{}
	sr.Project = project
	sr.GitRef = ref
	sr.Files = files
	v, err := query.Values(sr)
	if err != nil {
		common.ReportServerError(ctx, w, fmt.Errorf("failed to encode service request"))
		return
	}
	t := taskqueue.NewPOSTTask("/queue", v)
	if _, err := taskqueue.Add(ctx, t, "service-queue"); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	// Return the landing page with a status message.
	common.ShowBasePage(appengine.NewContext(r), w, "Analysis request sent.")
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	r.ParseForm()
	log.Infof(ctx, "Raw analyze queue request: %v", r.Form)

	// Parse service request.
	if err := r.ParseForm(); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	sr, err := pipeline.ParseServiceRequest(r.Form)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Received service request: %v", sr)

	// TODO(emso): Verify that the project in the request is known.
	// TODO(emso): Verify that the user making the request has permission.
	// TODO(emso): Verify that there is no current run for this request (map hashed requests to run IDs).

	// TODO(emso): Read Git repo info from the configuration projects/ endpoint.
	repo := "https://chromium-review.googlesource.com/playground/gerrit-tricium"

	// Create run entry.
	run := &track.Run{
		Received: time.Now(),
		State:    track.Received,
		Project:  sr.Project,
		Files:    sr.Files,
		GitRepo:  repo,
		GitRef:   sr.GitRef,
	}
	key := datastore.NewIncompleteKey(ctx, "Run", nil)
	key, err = datastore.Put(ctx, key, run)
	if err != nil {
		common.ReportServerError(ctx, w, fmt.Errorf("Failed to add run entry: %v", err))
		return
	}

	// Launch workflow, enqueue launch request.
	rl := pipeline.LaunchRequest{}
	rl.RunID = key.IntID()
	rl.Project = sr.Project
	rl.Files = sr.Files
	rl.GitRepo = repo
	rl.GitRef = sr.GitRef
	vl, err := query.Values(rl)
	if err != nil {
		common.ReportServerError(ctx, w, fmt.Errorf("failed to encode launch request"))
		return
	}
	tl := taskqueue.NewPOSTTask("/launcher/queue", vl)
	if _, err := taskqueue.Add(ctx, tl, "launcher-queue"); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
}
