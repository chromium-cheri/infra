// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tracker

import (
	"fmt"

	"github.com/google/go-querystring/query"
	tq "github.com/luci/gae/service/taskqueue"

	"golang.org/x/net/context"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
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
	if req.IsolatedInputHash == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing input hash")
	}
	if req.GetExitCode() == nil  {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing exit code")
	}
	if err := workerDone(c, req); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to track worker completion: %v", err)
	}
	return &admin.WorkerDoneResponse{}, nil
}

func workerDone(c context.Context, req *admin.WorkerDoneRequest) error {
	logging.Infof(c, "[tracker] Worker done (run ID: %s, worker: %s)", req.RunID, req.Worker)
	runKey, analyzerKey, workerKey := createKeys(c, req.RunID, req.Worker)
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
		if rr.ExitCode != 0 {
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


	logging.Infof(c, "[tracker] Worker launched (run ID: %s, worker: %s)", req.RunID, req.Worker)
	_, analyzerKey, workerKey := createKeys(c, req.RunID, req.Worker)
	logging.Infof(c, "[tracker] Looking up worker, key: %s", workerKey)
	return ds.RunInTransaction(c, func(c context.Context) (err error) {
		done := make(chan error)
		defer func() {
			if err2 := <-done; err == nil {
				err = err2
			}
		}()
		// Update worker state, set to launched.
		go func() {
			w := &track.WorkerInvocation{
				ID:     workerKey.StringID(),
				Parent: workerKey.Parent(),
			}
			if err := ds.Get(c, w); err != nil {
				done <- fmt.Errorf("failed to retrieve worker: %v", err)
				return
			}
			w.State = track.Launched
			if err := ds.Put(c, w); err != nil {
				done <- fmt.Errorf("failed to mark worker as launched: %v", err)
				return
			}
			done <- nil
		}()
		// Maybe update analyzer state, set to launched.
		a := &track.AnalyzerInvocation{
			ID:     analyzerKey.StringID(),
			Parent: analyzerKey.Parent(),
		}
		if err := ds.Get(c, a); err != nil {
			return fmt.Errorf("failed to retrieve analyzer: %v", err)
		}
		if a.State == track.Pending {
			a.State = track.Launched
			if err := ds.Put(c, a); err != nil {
				return fmt.Errorf("failed to mark analyzer as launched: %v", err)
			}
		}
		return nil
	}, nil)
}

func createKeys(c context.Context, runID int64, worker string) (*ds.Key, *ds.Key, *ds.Key) {
	runKey := ds.NewKey(c, "Run", "", runID, nil)
	// Assuming that the analyzer name is included in the worker name, before the first underscore.
	analyzerName := strings.Split(worker, "_")[0]
	analyzerKey := ds.NewKey(c, "AnalyzerInvocation", analyzerName, 0, runKey)
	return runKey, analyzerKey, ds.NewKey(c, "WorkerInvocation", worker, 0, analyzerKey)
}
