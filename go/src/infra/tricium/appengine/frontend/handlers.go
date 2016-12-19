// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package frontend implements HTTP handlers for the default (frontend) module.
package frontend

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/google/go-querystring/query"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"

	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
	"infra/tricium/appengine/common/track"
)

func init() {
	http.HandleFunc("/", landingPageHandler)
	http.HandleFunc("/results", resultsPageHandler)
	http.HandleFunc("/internal/analyze", analyzeHandler)
	http.HandleFunc("/internal/queue", queueHandler)
}

func landingPageHandler(w http.ResponseWriter, r *http.Request) {
	common.ShowBasePage(appengine.NewContext(r), w, "This service is under construction.")
}

func resultsPageHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)
	// Read run state from datastore.
	q := datastore.NewQuery("Run").Order("-Received").Limit(20)
	var runs []track.Run
	_, err := q.GetAll(ctx, &runs)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	// Show results template.
	d := map[string]interface{}{
		"Runs": runs,
	}
	t := template.Must(template.ParseFiles("templates/results.html"))
	if err := t.Execute(w, d); err != nil {
		common.ReportServerError(ctx, w, err)
	}
}

func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	r.ParseForm()
	log.Infof(ctx, "Raw analyze request: %v", r.Form)

	// Verify form values.
	project := r.FormValue("Project")
	ref := r.FormValue("GitRef")
	path := []string{}
	for _, p := range r.Form["Path[]"] {
		path = append(path, p)
	}
	if project == "" || ref == "" || len(path) == 0 {
		common.ReportServerError(ctx, w, errors.New("missing required information"))
		return
	}

	// Add to the service queue.
	sr := pipeline.ServiceRequest{
		Project: project,
		GitRef:  ref,
		Path:    path,
	}
	v, err := query.Values(sr)
	if err != nil {
		common.ReportServerError(ctx, w, errors.New("failed to encode service request"))
		return
	}
	t := taskqueue.NewPOSTTask("/internal/queue", v)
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
		Path:     sr.Path,
		GitRepo:  repo,
		GitRef:   sr.GitRef,
	}
	key := datastore.NewIncompleteKey(ctx, "Run", nil)
	key, err = datastore.Put(ctx, key, run)
	if err != nil {
		common.ReportServerError(ctx, w, fmt.Errorf("failed to add run entry: %v", err))
		return
	}

	// Launch workflow, enqueue launch request.
	rl := pipeline.LaunchRequest{
		RunID:   key.IntID(),
		Project: sr.Project,
		Path:    sr.Path,
		GitRepo: repo,
		GitRef:  sr.GitRef,
	}
	vl, err := query.Values(rl)
	if err != nil {
		common.ReportServerError(ctx, w, errors.New("failed to encode launch request"))
		return
	}
	tl := taskqueue.NewPOSTTask("/launcher/internal/queue", vl)
	if _, err := taskqueue.Add(ctx, tl, "launcher-queue"); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
}
