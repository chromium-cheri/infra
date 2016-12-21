// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package frontend implements HTTP handlers for the default (frontend) module.
package frontend

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/google/go-querystring/query"
	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/appengine/gaemiddleware"
	"github.com/luci/luci-go/common/lhttp"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/grpc/discovery"
	"github.com/luci/luci-go/grpc/prpc"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/pipeline"
	"infra/tricium/appengine/common/track"
)

var baseTemplate = template.Must(template.ParseFiles("templates/base.html"))
var resultsTemplate = template.Must(template.ParseFiles("templates/results.html"))

func init() {
	r := router.New()
	basemw := gaemiddleware.BaseProd()

	gaemiddleware.InstallHandlers(r, basemw)

	r.POST("/internal/analyze", basemw, analyzeHandler)
	r.POST("/internal/queue", basemw, queueHandler)
	r.GET("/results", basemw, resultsPageHandler)
	r.GET("/", basemw, landingPageHandler)

	// Configure pRPC server.
	server := prpc.Server{
		Authenticator: prpc.NoAuthenticator,
	}
	tricium.RegisterTriciumServer(&server, &TriciumServer{})
	discovery.Enable(&server)
	server.InstallHandlers(r, basemw)

	// Plug the router into std HTTP stack.
	http.DefaultServeMux.Handle("/", r)
}

func landingPageHandler(c *router.Context) {
	showBasePage(c, "This service is under construction.")
}

func resultsPageHandler(ctx *router.Context) {
	c := ctx.Context
	// Read run state from datastore.
	q := ds.NewQuery("Run").Order("-Received").Limit(20)
	var runs []track.Run
	if err := ds.GetAll(c, q, &runs); err != nil {
		logging.WithError(err).Errorf(c, "Failed to read Run entries")
		return
	}
	// Show results template.
	d := map[string]interface{}{
		"Runs": runs,
	}
	if err := resultsTemplate.Execute(ctx.Writer, d); err != nil {
		logging.WithError(err).Errorf(c, "Failed to execute results template")
	}
}

func analyzeHandler(ctx *router.Context) {
	r, c := ctx.Request, ctx.Context

	// Verify form values.
	r.ParseForm()
	project := r.FormValue("Project")
	ref := r.FormValue("GitRef")
	path := []string{}
	for _, p := range r.Form["Path[]"] {
		path = append(path, p)
	}
	if project == "" || ref == "" || len(path) == 0 {
		logging.Errorf(c, "Missing information in form")
		return
	}

	// Add to the service queue.
	sr := pipeline.ServiceRequest{
		Project: project,
		GitRef:  ref,
		Paths:   path,
	}

	logging.Infof(c, "[frontend] Service request: %# v", sr)

	v, err := query.Values(sr)
	if err != nil {
		logging.WithError(err).Errorf(c, "Failed to encode service request")
		return
	}
	t := tq.NewPOSTTask("/internal/queue", v)
	if err := tq.Add(c, "service-queue", t); err != nil {
		logging.WithError(err).Errorf(c, "Failed to enqueue service request")
		return
	}

	// Return the landing page with a status message.
	showBasePage(ctx, "Analysis request sent.")

	logging.Infof(c, "[frontend] Analysis request enqueued")
}

func queueHandler(ctx *router.Context) {
	r, c := ctx.Request, ctx.Context
	// Parse service request.
	r.ParseForm()
	if err := r.ParseForm(); err != nil {
		logging.WithError(err).Errorf(c, "Failed to parse service queue form")
		return
	}
	sr, err := pipeline.ParseServiceRequest(r.Form)
	if err != nil {
		logging.WithError(err).Errorf(c, "Failed to parse service request form")
		return
	}
	logging.Infof(c, "[frontend] Parsed service queue request (project: %s, Git ref: %s)", sr.Project, sr.GitRef)
	logging.Infof(c, "[frontend] Client host %s", r.Host)
	// Send Analyze RPC
	tr, err := auth.GetRPCTransport(c, auth.AsSelf)
	if err != nil {
		panic(err)
	}
	client := &prpc.Client{
		C:       &http.Client{Transport: tr},
		Host:    r.Host,
		Options: prpc.DefaultOptions(),
	}
	client.Options.Insecure = lhttp.IsLocalHost(r.Host)
	tc := tricium.NewTriciumPRPCClient(client)

	res, err := tc.Analyze(c, &tricium.TriciumRequest{
		Project: sr.Project,
		GitRef:  sr.GitRef,
		Paths:   sr.Paths,
	})
	if err != nil {
		logging.WithError(err).Errorf(c, "Failed to call Tricium.Analyze RPC")
		return
	}
	if res.GetErrorCode() != tricium.ErrorCode_SUCCESS {
		logging.Errorf(c, "Tricium.Analyze RPC failed, result code: %d", res.ErrorCode)
	}
}

func showBasePage(c *router.Context, m string) {
	u := map[string]interface{}{
		"StatusMsg": m,
	}
	c.Writer.Header().Set("Content-Type", "text/html")
	if err := baseTemplate.Execute(c.Writer, u); err != nil {
		fmt.Fprintln(c.Writer, "error showing base page")
	}
}
