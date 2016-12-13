// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers to the driver module.
package handlers

import (
	"fmt"
	"net/http"

	"github.com/google/go-querystring/query"

	"google.golang.org/appengine"
	"google.golang.org/appengine/log"
	"google.golang.org/appengine/taskqueue"

	"infra/tricium/service/common"
)

func init() {
	http.HandleFunc("/driver/queue", queueHandler)
}

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Parse driver request.
	if err := r.ParseForm(); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	dr, err := common.ParseDriverRequest(r.Form)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Received driver request: %v", dr)

	if dr.Kind == common.TRIGGER {
		// TODO(emso): Read workflow config.
		// TODO(emso): Runtime type check.
		// TODO(emso): Isolate swarming input.
		// TODO(emso): Launch swarming task and get actual task URL.
		taskURL := "https://chromium-swarm-dev.appspot.com"

		// Report progress, enqueue reporter request, marking worker as launched.
		rr := common.ReporterRequest{}
		rr.Kind = common.WorkerLaunched
		rr.RunID = dr.RunID
		rr.Worker = dr.Worker
		rr.IsolatedInput = dr.IsolatedInput
		rr.TaskURL = taskURL
		vr, err := query.Values(rr)
		if err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("failed to encode reporter request"))
			return
		}
		tr := taskqueue.NewPOSTTask("/reporter/queue", vr)
		if _, err := taskqueue.Add(ctx, tr, "reporter-queue"); err != nil {
			common.ReportServerError(ctx, w, err)
			return
		}
	}

	if dr.Kind == common.COLLECT {
		// TODO(emso): Read workflow config.
		// TODO(emso): Collect results from swarming task, getting actual isolated output and exit code.
		isolatedOutput := "abcdefg"
		exitCode := 0

		// Report progress, enqueue reporter request, marking worker as launched.
		rr := common.ReporterRequest{}
		rr.Kind = common.WorkerDone
		rr.RunID = dr.RunID
		rr.Worker = dr.Worker
		rr.IsolatedOutput = isolatedOutput
		rr.ExitCode = exitCode
		vr, err := query.Values(rr)
		if err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("failed to encode reporter request"))
			return
		}
		tr := taskqueue.NewPOSTTask("/reporter/queue", vr)
		if _, err := taskqueue.Add(ctx, tr, "reporter-queue"); err != nil {
			common.ReportServerError(ctx, w, err)
			return
		}

		// TODO(emso): Get actual successors for this worker from the workflow config.
		successors := []string{}
		// TODO(emso): Massage actual isolated output to isolated input for successors.
		isolatedInput := "abcdefg"

		// Trigger root workers, enqueue driver requests.
		for _, worker := range successors {
			rd := common.DriverRequest{}
			rd.Kind = common.TRIGGER
			rd.RunID = dr.RunID
			rd.IsolatedInput = isolatedInput
			rd.Worker = worker
			vd, err := query.Values(rd)
			if err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("failed to encode launch request"))
				return
			}
			td := taskqueue.NewPOSTTask("/driver/queue", vd)
			if _, err := taskqueue.Add(ctx, td, "driver-queue"); err != nil {
				common.ReportServerError(ctx, w, err)
				return
			}
		}
	}
}
