// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tracker

import (
	"fmt"
	"strings"

	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common/track"
)

// WorkerDone tracks the completion of a worker.
func (*trackerServer) WorkerDone(c context.Context, req *admin.WorkerDoneRequest) (*admin.WorkerDoneResponse, error) {
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if req.Worker == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing worker")
	}
	if req.IsolatedOutputHash == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing output hash")
	}
	// TODO(emso): check exit code
	if err := workerDone(c, req); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to track worker completion: %v", err)
	}
	return &admin.WorkerDoneResponse{}, nil
}

func workerDone(c context.Context, req *admin.WorkerDoneRequest) error {
	logging.Infof(c, "[tracker] Worker done (run ID: %s, worker: %s)", req.RunId, req.Worker)
	runKey, analyzerKey, workerKey := createKeys(c, req.RunId, req.Worker)
	err := ds.RunInTransaction(c, func(c context.Context) error {
		// Update worker state, set to done-*.
		w := &track.WorkerInvocation{
			ID:     workerKey.StringID(),
			Parent: workerKey.Parent(),
		}
		if err := ds.Get(c, w); err != nil {
			return fmt.Errorf("failed to retrieve worker: %v", err)
		}
		// TODO(emso): add DoneFailure if results
		if req.ExitCode != 0 {
			w.State = track.DoneException
		} else {
			w.State = track.DoneSuccess
		}
		// TODO(emso): add result details from isolated output.
		if err := ds.Put(c, w); err != nil {
			return fmt.Errorf("failed to mark worker as done-*: %v", err)
		}
		return nil
	}, nil)
	if err != nil {
		return err
	}
	return propagateStateUpdate(c, runKey, analyzerKey)
}

func propagateStateUpdate(c context.Context, runKey, analyzerKey *ds.Key) error {
	// Fetch workers of analyzer.
	var workers []*track.WorkerInvocation
	if err := ds.GetAll(c, ds.NewQuery("WorkerInvocation").Ancestor(analyzerKey), &workers); err != nil {
		return fmt.Errorf("failed to retrieve worker invocations: %v", err)
	}
	// Update analyzer state, set to done-* if all workers are done.
	analyzer := &track.AnalyzerInvocation{
		ID:     analyzerKey.StringID(),
		Parent: analyzerKey.Parent(),
	}
	err := ds.RunInTransaction(c, func(c context.Context) error {
		if err := ds.Get(c, analyzer); err != nil {
			return fmt.Errorf("failed to retrieve analyzer: %v", err)
		}
		// Assume analyzer success and then review state of workers.
		prevState := analyzer.State
		analyzer.State = track.DoneSuccess
		for _, w := range workers {
			// When all workers are done, aggregate the result.
			// All worker DoneSuccess -> analyzer DoneSuccess
			// One or more workers DoneFailure -> analyzer DoneFailure
			// If not DoneFailure, then one or more workers DoneException -> analyzer DoneException
			if w.State.IsDone() {
				if w.State == track.DoneFailure {
					analyzer.State = track.DoneFailure
				} else if w.State == track.DoneException && analyzer.State == track.DoneSuccess {
					analyzer.State = track.DoneException
				}
			} else {
				// Found non-done worker, no change to be made - abort.
				return nil
			}
		}
		// If state change for analyzer, store updated analyzer state.
		if prevState != analyzer.State {
			if err := ds.Put(c, analyzer); err != nil {
				return fmt.Errorf("failed to mark analyzer as done-*: %v", err)
			}
		}
		return nil
	}, nil)
	if err != nil {
		return err
	}

	// If the analyzer is still launched mode, then we have nothing to propagate. Stop here.
	if analyzer.State == track.Launched {
		return nil
	}

	// Fetch analyzers of run.
	var analyzers []*track.AnalyzerInvocation
	if err := ds.GetAll(c, ds.NewQuery("AnalyzerInvocation").Ancestor(runKey), &analyzers); err != nil {
		return fmt.Errorf("failed to retrieve analyzer invocations: %v", err)
	}

	// Maybe update run state.
	err = ds.RunInTransaction(c, func(c context.Context) error {
		run := &track.Run{ID: runKey.IntID()}
		if err := ds.Get(c, run); err != nil {
			return fmt.Errorf("failed to retrieve run: %v", err)
		}
		// Store previous run state and assume success.
		prevState := run.State
		run.State = track.DoneSuccess
		for _, a := range analyzers {
			// When all analyzers are done, aggregate the result.
			// All analyzers DoneSuccess -> run DoneSuccess
			// One or more analyzers DoneFailure -> run DoneFailure
			// If not DoneFailure, then one or more analyzers DoneException -> run DoneException
			if a.State.IsDone() {
				if a.State == track.DoneFailure {
					run.State = track.DoneFailure
				} else if a.State == track.DoneException && run.State == track.DoneSuccess {
					run.State = track.DoneException
				}
			} else {
				// Found non-done analyzer, nothing to update - abort.
				return nil
			}
		}
		if prevState != run.State {
			// Update run state.
			if err := ds.Put(c, runKey, run); err != nil {
				return fmt.Errorf("failed to mark run as done-*: %v", err)
			}
		}
		return nil
	}, nil)
	if err != nil {
		return err
	}
	return nil
}

func createKeys(c context.Context, runID int64, worker string) (*ds.Key, *ds.Key, *ds.Key) {
	runKey := ds.NewKey(c, "Run", "", runID, nil)
	// Assuming that the analyzer name is included in the worker name, before the first underscore.
	analyzerName := strings.Split(worker, "_")[0]
	analyzerKey := ds.NewKey(c, "AnalyzerInvocation", analyzerName, 0, runKey)
	return runKey, analyzerKey, ds.NewKey(c, "WorkerInvocation", worker, 0, analyzerKey)
}
