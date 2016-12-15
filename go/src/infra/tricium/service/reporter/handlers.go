// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package handlers implements HTTP handlers for the reporter module.
package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"golang.org/x/net/context"

	"google.golang.org/appengine"
	"google.golang.org/appengine/datastore"
	"google.golang.org/appengine/log"

	"infra/tricium/service/common"
	"infra/tricium/service/common/config"
	"infra/tricium/service/common/pipeline"
	"infra/tricium/service/common/track"
)

func init() {
	http.HandleFunc("/results", resultsPageHandler)
	http.HandleFunc("/reporter/internal/queue", queueHandler)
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

func queueHandler(w http.ResponseWriter, r *http.Request) {
	ctx := appengine.NewContext(r)

	// Parse reporter request.
	if err := r.ParseForm(); err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}
	rr, err := pipeline.ParseReporterRequest(r.Form)
	if err != nil {
		common.ReportServerError(ctx, w, err)
		return
	}

	log.Infof(ctx, "Received reporter request: %v", rr)

	if rr.Kind == pipeline.ReportWorkflowLaunched {
		// Update state of run to launched.
		run := &track.Run{}
		runKey := datastore.NewKey(ctx, "Run", "", rr.RunID, nil)
		if err := datastore.Get(ctx, runKey, run); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve run: %v", err))
			return
		}
		run.State = track.Launched
		if _, err := datastore.Put(ctx, runKey, run); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark workflow as launched: %v", err))
			return
		}
		// Read workflow config from datastore and add tracking entries for analyzers and workers.
		workflowKey := datastore.NewKey(ctx, "Workflow", "", rr.RunID, nil)
		e := new(common.Entity)
		if err := datastore.Get(ctx, workflowKey, e); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve workflow config: %v", err))
			return
		}
		wf := &config.Workflow{}
		json.Unmarshal(e.Value, wf)
		log.Infof(ctx, "Read workflow config: %v", wf)
		if err := enableTrackingOfWorkflow(ctx, wf, runKey); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to enable tracking of workflow: %v", err))
			return
		}
	}

	if rr.Kind == pipeline.ReportWorkerLaunched {
		runKey := datastore.NewKey(ctx, "Run", "", rr.RunID, nil)
		// Assuming that the analyzer name is included in the worker name, before the first underscore.
		analyzerName := strings.Split(rr.Worker, "_")[0]
		analyzerKey := datastore.NewKey(ctx, "Analyzer", analyzerName, 0, runKey)
		workerKey := datastore.NewKey(ctx, "Worker", rr.Worker, 0, analyzerKey)
		log.Infof(ctx, "Looking up worker, key: %s", workerKey)
		// Update worker state, set to launched.
		worker := &track.Worker{}
		if err := datastore.Get(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			return
		}
		worker.State = track.Launched
		if _, err := datastore.Put(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark worker as launched: %v", err))
			return
		}
		// Maybe update analyzer state, set to launched.
		analyzer := &track.Analyzer{}
		if err := datastore.Get(ctx, analyzerKey, analyzer); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
			return
		}
		if analyzer.State == track.Received {
			analyzer.State = track.Launched
			if _, err := datastore.Put(ctx, analyzerKey, analyzer); err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark analyzer as launched: %v", err))
				return
			}
		}
	}

	if rr.Kind == pipeline.ReportWorkerDone {
		runKey := datastore.NewKey(ctx, "Run", "", rr.RunID, nil)
		// Assuming that the analyzer name is included in the worker name, before the first underscore.
		analyzerName := strings.Split(rr.Worker, "_")[0]
		analyzerKey := datastore.NewKey(ctx, "Analyzer", analyzerName, 0, runKey)
		workerKey := datastore.NewKey(ctx, "Worker", rr.Worker, 0, analyzerKey)
		// Update worker state, set to done-*.
		worker := &track.Worker{}
		if err := datastore.Get(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			return
		}
		// TODO(emso): add DoneFailure if results
		if rr.ExitCode != 0 {
			worker.State = track.DoneException
		} else {
			worker.State = track.DoneSuccess
		}
		if _, err := datastore.Put(ctx, workerKey, worker); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to mark worker as done-*: %v", err))
			return
		}
		// TODO(emso): add result details from isolated output.

		// Update analyzer state, set to done-* if all workers are done.
		analyzer := &track.Analyzer{}
		if err := datastore.Get(ctx, analyzerKey, analyzer); err != nil {
			common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
			return
		}
		// Assume analyzer success and then review state of workers.
		prevState := analyzer.State
		analyzer.State = track.DoneSuccess
		q := datastore.NewQuery("Worker").Ancestor(analyzerKey)
		t := q.Run(ctx)
		for {
			aw := track.Worker{}
			_, err := t.Next(&aw)
			if err == datastore.Done {
				break
			}
			if err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve worker: %v", err))
			}
			// When all workers are done, aggregate the result.
			// All worker DoneSuccess -> analyzer DoneSuccess
			// One or more workers DoneFailure -> analyzer DoneFailure
			// If not DoneFailure, then one or more workers DoneException -> analyzer DoneException
			if aw.State == track.DoneSuccess || aw.State == track.DoneFailure || aw.State == track.DoneException {
				if aw.State == track.DoneFailure {
					analyzer.State = track.DoneFailure
				} else if aw.State == track.DoneException && analyzer.State == track.DoneSuccess {
					analyzer.State = track.DoneException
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
			run := &track.Run{}
			if err := datastore.Get(ctx, runKey, run); err != nil {
				common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve run: %v", err))
				return
			}
			// Store previous run state and assume success.
			prevState = run.State
			run.State = track.DoneSuccess
			q := datastore.NewQuery("Analyzer").Ancestor(runKey)
			t := q.Run(ctx)
			for {
				a := track.Analyzer{}
				_, err := t.Next(&a)
				if err == datastore.Done {
					break
				}
				if err != nil {
					common.ReportServerError(ctx, w, fmt.Errorf("Failed to retrieve analyzer: %v", err))
				}
				// When all analyzers are done, aggregate the result.
				// All analyzers DoneSuccess -> run DoneSuccess
				// One or more analyzers DoneFailure -> run DoneFailure
				// If not DoneFailure, then one or more analyzers DoneException -> run DoneException
				if a.State == track.DoneSuccess || a.State == track.DoneFailure || a.State == track.DoneException {
					if a.State == track.DoneFailure {
						run.State = track.DoneFailure
					} else if a.State == track.DoneException && run.State == track.DoneSuccess {
						run.State = track.DoneException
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

type analyzerWorker struct {
	Analyzer *track.Analyzer
	Worker   []*track.Worker
}

func enableTrackingOfWorkflow(ctx context.Context, wf *config.Workflow, runKey *datastore.Key) error {
	// Extract analyzer-*worker structure from workflow config.
	am := make(map[string]*analyzerWorker)
	for _, w := range wf.Workers {
		analyzer := strings.Split(w.Name, "_")[0]
		a, ok := am[analyzer]
		if !ok {
			a = &analyzerWorker{
				Analyzer: &track.Analyzer{
					Name: analyzer,
				},
			}
			am[analyzer] = a
		}
		aw := &track.Worker{
			Name:     w.Name,
			State:    track.Received,
			Platform: w.Platform,
		}
		for _, n := range w.Next {
			aw.Next = append(aw.Next, n)
		}
		a.Worker = append(a.Worker, aw)
		log.Infof(ctx, "Found analyzer/worker: %v", a)
	}
	log.Infof(ctx, "Extracted analyzers and workers from config: %v", am)
	// Store tracking entries.
	for k, v := range am {
		analyzerKey := datastore.NewKey(ctx, "Analyzer", k, 0, runKey)
		log.Infof(ctx, "Storing tracking entry for analyzer: %s, %v", analyzerKey, v.Analyzer)
		if _, err := datastore.Put(ctx, analyzerKey, v.Analyzer); err != nil {
			return fmt.Errorf("Failed to store entry for analyzer tracking: %v", err)
		}
		for _, tw := range v.Worker {
			workerKey := datastore.NewKey(ctx, "Worker", tw.Name, 0, analyzerKey)
			log.Infof(ctx, "Storing tracking entry for worker: %s, %v", workerKey, tw)
			if _, err := datastore.Put(ctx, workerKey, tw); err != nil {
				return fmt.Errorf("Failed to store entry for analyzer tracking: %v", err)
			}
		}
	}
	return nil
}
