// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the reporter module.
package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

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

	if rr.Kind == common.RequestReceived {
		run := &common.Run{
			ID:       rr.RunID,
			Received: time.Now(),
			State:    common.RECEIVED,
			Project:  rr.Project,
			Files:    rr.Files,
			GitRepo:  rr.GitRepo,
			GitRef:   rr.GitRef,
		}
		key := datastore.NewKey(ctx, "Run", run.ID, 0, nil)
		if _, err := datastore.Put(ctx, key, run); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark run as received: %v", err))
			return
		}
	}

	if rr.Kind == common.WorkflowLaunched {
		run := &common.Run{}
		runKey := datastore.NewKey(ctx, "Run", rr.RunID, 0, nil)
		if err := datastore.Get(ctx, runKey, run); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve run: %v", err))
			return
		}
		run.State = common.LAUNCHED
		if _, err := datastore.Put(ctx, runKey, run); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark workflow as launched: %v", err))
			return
		}
		// TODO(emso): Add entries for tracking of workers, read workflow config from storage, add with state RECEIVED
	}

	if rr.Kind == common.WorkerLaunched {
		runKey := datastore.NewKey(ctx, "Run", rr.RunID, 0, nil)
		// Assuming that the analyzer name is included in the worker name, before the first underscore.
		analyzerName := strings.Split(rr.Worker, "_")[0]
		analyzerKey := datastore.NewKey(ctx, "Analyzer", analyzerName, 0, runKey)
		workerKey := datastore.NewKey(ctx, "Worker", rr.Worker, 0, analyzerKey)
		// Update worker state, set to launched.
		worker := &common.Worker{}
		if err := datastore.Get(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			return
		}
		worker.State = common.LAUNCHED
		if _, err := datastore.Put(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark worker as launched: %v", err))
			return
		}
		// Maybe update analyzer state, set to launched.
		analyzer := &common.Analyzer{}
		if err := datastore.Get(ctx, analyzerKey, analyzer); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
			return
		}
		if analyzer.State == common.RECEIVED {
			analyzer.State = common.LAUNCHED
			if _, err := datastore.Put(ctx, analyzerKey, analyzer); err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark analyzer as launched: %v", err))
				return
			}
		}
	}

	if rr.Kind == common.WorkerDone {
		runKey := datastore.NewKey(ctx, "Run", rr.RunID, 0, nil)
		// Assuming that the analyzer name is included in the worker name, before the first underscore.
		analyzerName := strings.Split(rr.Worker, "_")[0]
		analyzerKey := datastore.NewKey(ctx, "Analyzer", analyzerName, 0, runKey)
		workerKey := datastore.NewKey(ctx, "Worker", rr.Worker, 0, analyzerKey)
		// Update worker state, set to done-*.
		worker := &common.Worker{}
		if err := datastore.Get(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			return
		}
		// TODO(emso): add DONE_FAILURE if results
		if rr.ExitCode != 0 {
			worker.State = common.DONE_EXCEPTION
		} else {
			worker.State = common.DONE_SUCCESS
		}
		if _, err := datastore.Put(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark worker as done-*: %v", err))
			return
		}
		// TODO(emso): add result details from isolated output.

		// Update analyzer state, set to done-* if all workers are done.
		analyzer := &common.Analyzer{}
		if err := datastore.Get(ctx, analyzerKey, analyzer); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
			return
		}
		// Assume analyzer success and then review state of workers.
		prevState := analyzer.State
		analyzer.State = common.DONE_SUCCESS
		q := datastore.NewQuery("Worker").Ancestor(analyzerKey)
		t := q.Run(ctx)
		for {
			aw := common.Worker{}
			_, err := t.Next(&aw)
			if err == datastore.Done {
				break
			}
			if err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			}
			// When all workers are done, aggregate the result.
			// All worker DONE_SUCCESS -> analyzer DONE_SUCCESS
			// One or more workers DONE_FAILURE -> analyzer DONE_FAILURE
			// If not DONE_FAILURE, then one or more workers DONE_EXCEPTION -> analyzer DONE_EXCEPTION
			if aw.State == common.DONE_SUCCESS || aw.State == common.DONE_FAILURE || aw.State == common.DONE_EXCEPTION {
				if aw.State == common.DONE_FAILURE {
					analyzer.State = common.DONE_FAILURE
				} else if aw.State == common.DONE_EXCEPTION && analyzer.State == common.DONE_SUCCESS {
					analyzer.State = common.DONE_EXCEPTION
				}
			} else {
				// Found non-done worker, reset analyzer state and stop.
				analyzer.State = prevState
				break
			}
		}

		// If state change for analyzer, store analyzer state and update run state.
		if prevState != analyzer.State {
			// Update analyzer state.
			if _, err := datastore.Put(ctx, analyzerKey, analyzer); err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark analyzer as done-*: %v", err))
				return
			}
			// Maybe update run state.
			run := &common.Run{}
			if err := datastore.Get(ctx, runKey, analyzer); err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve run: %v", err))
				return
			}
			// Store previous run state and assume success.
			prevState = run.State
			run.State = common.DONE_SUCCESS
			q := datastore.NewQuery("Analyzer").Ancestor(runKey)
			t := q.Run(ctx)
			for {
				a := common.Analyzer{}
				_, err := t.Next(&a)
				if err == datastore.Done {
					break
				}
				if err != nil {
					common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
				}
				// When all analyzers are done, aggregate the result.
				// All analyzers DONE_SUCCESS -> run DONE_SUCCESS
				// One or more analyzers DONE_FAILURE -> run DONE_FAILURE
				// If not DONE_FAILURE, then one or more analyzers DONE_EXCEPTION -> run DONE_EXCEPTION
				if a.State == common.DONE_SUCCESS || a.State == common.DONE_FAILURE || a.State == common.DONE_EXCEPTION {
					if a.State == common.DONE_FAILURE {
						run.State = common.DONE_FAILURE
					} else if a.State == common.DONE_EXCEPTION && run.State == common.DONE_SUCCESS {
						run.State = common.DONE_EXCEPTION
					}
				} else {
					// Found non-done analyzer, reset run state and stop.
					run.State = prevState
					break
				}
			}
			if prevState != run.State {
				// Update run state.
				if _, err := datastore.Put(ctx, runKey, run); err != nil {
					common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark run as done-*: %v", err))
					return
				}
			}
		}
	}
}
