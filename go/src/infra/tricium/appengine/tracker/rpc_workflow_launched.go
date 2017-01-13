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
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
)

// TrackerServer represents the Tricium pRPC Tracker server.
type trackerServer struct{}

var server = &trackerServer{}

// WorkflowLaunched tracks the launch of a workflow.
func (*trackerServer) WorkflowLaunched(c context.Context, req *admin.WorkflowLaunchedRequest) (*admin.WorkflowLaunchedResponse, error) {
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if err := workflowLaunched(c, req, &common.DatastoreConfigProvider{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to track workflow launched: %v", err)
	}
	return &admin.WorkflowLaunchedResponse{}, nil
}

func workflowLaunched(c context.Context, req *admin.WorkflowLaunchedRequest, wp common.WorkflowProvider) error {
	wf, err := wp.ReadConfigForRun(c, req.RunId)
	if err != nil {
		return fmt.Errorf("failed to read workflow config: %v", err)
	}
	return ds.RunInTransaction(c, func(c context.Context) error {
		run := &track.Run{ID: req.RunId}
		if err := ds.Get(c, run); err != nil {
			return fmt.Errorf("failed to retrieve run entry (run ID: %d): %v", run.ID, err)
		}
		run.State = track.Launched
		if err := ds.Put(c, run); err != nil {
			return fmt.Errorf("failed to mark workflow as launched: %v", err)
		}
		if err := enableTrackingOfWorkers(c, wf, run); err != nil {
			return fmt.Errorf("failed to enable tracking of workers: %v", err)
		}
		return nil
	}, nil)
}

// enableTrackingOfWorkers adds tracking entries for analyzer and worker invocations to
// enable tracking of progress and results.
func enableTrackingOfWorkers(c context.Context, wf *admin.Workflow, run *track.Run) error {
	aw := extractAnalyzerWorkerStructure(c, wf)
	logging.Infof(c, "[tracker] Extracted analyzers and workers from config: %# v", aw)
	// Store analyzer invocation entries.
	entities := make([]interface{}, 0, len(aw))
	for _, v := range aw {
		logging.Infof(c, "[tracker] Analyzer entry (run ID: %s, analyzer: %v)", run.ID, v.Analyzer)
		v.Analyzer.Parent = ds.KeyForObj(c, run)
		entities = append(entities, v.Analyzer)
	}
	// Store worker invocation entries.
	for _, v := range aw {
		for _, vv := range v.Workers {
			logging.Infof(c, "[tracker] Worker entry (run ID: %s, worker: %v)", run.ID, vv.Name)
			vv.Parent = ds.KeyForObj(c, v.Analyzer)
			entities = append(entities, vv)
		}
	}
	if err := ds.Put(c, entities); err != nil {
		return fmt.Errorf("failed to store analyzer and worker entries: %v", err)
	}
	return nil
}

type analyzerToWorkers struct {
	Analyzer *track.AnalyzerInvocation
	Workers  []*track.WorkerInvocation
}

// extractAnalyzerWorkerStructure extracts analyzer-*worker structure from workflow config.
func extractAnalyzerWorkerStructure(c context.Context, wf *admin.Workflow) map[string]*analyzerToWorkers {
	m := map[string]*analyzerToWorkers{}
	for _, w := range wf.Workers {
		analyzer := strings.Split(w.Name, "_")[0]
		a, ok := m[analyzer]
		if !ok {
			a = &analyzerToWorkers{
				Analyzer: &track.AnalyzerInvocation{
					ID:    analyzer,
					Name:  analyzer,
					State: track.Pending,
				},
			}
			m[analyzer] = a
		}
		aw := &track.WorkerInvocation{
			ID:       w.Name,
			Name:     w.Name,
			State:    track.Pending,
			Platform: w.Platform,
		}
		for _, n := range w.Next {
			aw.Next = append(aw.Next, n)
		}
		a.Workers = append(a.Workers, aw)
		logging.Infof(c, "Found analyzer/worker: %v", a)
	}
	return m
}
