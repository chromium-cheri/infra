// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package frontend implements HTTP handlers for the default (frontend) module.
package frontend

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-querystring/query"

	"golang.org/x/net/context"

	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/router"
	"github.com/luci/luci-go/server/templates"

	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
	"infra/tricium/appengine/common/track"
)

func init() {
	r := router.New()
	base := common.MiddlewareForUI()

	// LUCI frameworks needs a bunch of routes exposed via default module.
	gaemiddleware.InstallHandlers(r, base)

	// TODO(emso): Should these use MiddlewareForInternal? Are they called by
	// end-users?
	r.POST("/internal/analyze", base, analyzeHandler)
	r.POST("/internal/queue", base, queueHandler)

	r.GET("/results", base, resultsPageHandler)
	r.GET("/", base, landingPageHandler)

	http.DefaultServeMux.Handle("/", r)
}

func landingPageHandler(c *router.Context) {
	templates.MustRender(c.Context, c.Writer, "pages/index.html", map[string]interface{}{
		"StatusMsg": "This service is under construction.",
	})
}

func resultsPageHandler(ctx *router.Context) {
	c := ctx.Context
	// Read run state from datastore.
	q := ds.NewQuery("Run").Order("-Received").Limit(20)
	var runs []track.Run
	if err := ds.GetAll(c, q, &runs); err != nil {
		logging.WithError(err).Errorf(c, "Failed to read run entries from datastore")
		return
	}
	// Show results template.
	templates.MustRender(c, ctx.Writer, "pages/results.html", map[string]interface{}{
		"Runs": runs,
	})
}

func analyzeHandler(ctx *router.Context) {
	c, r, w := ctx.Context, ctx.Request, ctx.Writer

	sr, err := parseRequestForm(r)
	if err != nil {
		logging.WithError(err).Errorf(c, "Failed to parse analyze request")
		w.WriteHeader(500)
		return
	}

	if _, err := analyze(c, sr); err != nil {
		logging.WithError(err).Errorf(c, "Analyze handler encountered errors")
		w.WriteHeader(500)
		return
	}

	logging.Infof(c, "Analyzer handler successfully completed")
	templates.MustRender(c, w, "pages/index.html", map[string]interface{}{
		"StatusMsg": "Analysis request sent.",
	})
	w.WriteHeader(200)
}

func parseRequestForm(r *http.Request) (*pipeline.ServiceRequest, error) {
	r.ParseForm()
	project := r.FormValue("Project")
	ref := r.FormValue("GitRef")
	paths := []string{}
	for _, p := range r.Form["Path[]"] {
		paths = append(paths, p)
	}
	if project == "" || ref == "" || len(paths) == 0 {
		return nil, fmt.Errorf("Missing required information, project: %s, ref: %s, paths: %v", project, ref, paths)
	}
	return &pipeline.ServiceRequest{
		Project: project,
		GitRef:  ref,
		Path:    paths,
	}, nil
}

func analyze(c context.Context, sr *pipeline.ServiceRequest) (int64, error) {

	// TODO(emso): Verify that the project in the request is known.
	// TODO(emso): Verify that the user making the request has permission.
	// TODO(emso): Verify that there is no current run for this request (map hashed requests to run IDs).

	// TODO(emso): Read Git repo info from the configuration projects/ endpoint.
	repo := "https://chromium-review.googlesource.com/playground/gerrit-tricium"

	run := &track.Run{
		Received: time.Now(),
		State:    track.Pending,
	}

	err := ds.RunInTransaction(c, func(c context.Context) error {
		// Add tracking entries for run and request.
		if err := ds.Put(c, run); err != nil {
			return err
		}

		logging.Infof(c, "[frontend] Run ID: %s, key: %s", run.ID, ds.KeyForObj(c, run))

		req := &track.ServiceRequest{
			Parent:  ds.KeyForObj(c, run),
			Project: sr.Project,
			Path:    sr.Path,
			GitRepo: repo,
			GitRef:  sr.GitRef,
		}
		if err := ds.Put(c, req); err != nil {
			return err
		}

		// Launch workflow, enqueue launch request.
		rl := pipeline.LaunchRequest{
			RunID:   run.ID,
			Project: sr.Project,
			Path:    sr.Path,
			GitRepo: repo,
			GitRef:  sr.GitRef,
		}
		v, err := query.Values(rl)
		if err != nil {
			return errors.New("failed to encode launch request")
		}
		t := tq.NewPOSTTask("/launcher/internal/queue", v)
		if err := tq.Add(c, "launcher-queue", t); err != nil {
			return err
		}
		return nil
	}, nil)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to track and launch request")
		return 0, err
	}
	return run.ID, nil
}

func queueHandler(ctx *router.Context) {
	c, r := ctx.Context, ctx.Request

	// Parse service request.
	if err := r.ParseForm(); err != nil {
		logging.WithError(err).Errorf(c, "Failed to parse service request form")
		return
	}
	sr, err := pipeline.ParseServiceRequest(r.Form)
	if err != nil {
		logging.WithError(err).Errorf(c, "Failed to parse service request")
		return
	}

	logging.Infof(c, "[frontend] Parsed service request (project: %s, Git ref: %s)", sr.Project, sr.GitRef)

	if _, err := analyze(c, sr); err != nil {
		logging.WithError(err).Errorf(c, "Failed to handle analyze request")
		return
	}
}
