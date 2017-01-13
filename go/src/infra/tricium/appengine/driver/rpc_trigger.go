// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"fmt"

	"github.com/google/go-querystring/query"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
)

// DriverServer represents the Tricium pRPC Driver server.
type driverServer struct{}

var server = &driverServer{}

type workflowProvider interface {
	readConfig(context.Context, string) (*admin.Workflow, error)
}

type luciConfigProvider struct {
}

// Trigger triggers processes one trigger request to the Tricium driver.
func (r *driverServer) Trigger(c context.Context, req *admin.TriggerRequest) (*admin.TriggerResponse, error) {
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if req.Worker == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing worker name")
	}
	if req.IsolatedInputHash == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing isolated input hash")
	}
	if err := trigger(c, req, &datastoreConfigProvider{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to trigger worker: %v", err)
	}
	return &admin.TriggerResponse{}, nil
}

func trigger(c context.Context, req *admin.TriggerRequest, wp workflowConfigProvider) error {
	logging.Infof(c, "[driver]: Received trigger request (run ID: %d, worker: %s)", req.RunId, req.Worker)
	_, err := wp.readConfig(c, req.RunId)
	if err != nil {
		return fmt.Errorf("Failed to read workflow config: %v", err)
	}
	// TODO(emso): Auth check.
	// TODO(emso): Runtime type check.
	// TODO(emso): Isolate swarming input.
	// TODO(emso): Launch swarming task and get actual task URL. Put
	// runID, worker name, and hash tp isolated input in pubsub userdata.
	swarmingURL := "https://chromium-swarm-dev.appspot.com"
	taskID := "123456789"
	// Report progress, enqueue reporter request, marking worker as launched.
	rr := pipeline.TrackRequest{
		Kind:          pipeline.TrackWorkerLaunched,
		RunID:         req.RunId,
		Worker:        req.Worker,
		IsolatedInput: req.IsolatedInputHash,
		SwarmingURL:   swarmingURL,
		TaskID:        taskID,
	}
	vr, err := query.Values(rr)
	if err != nil {
		return fmt.Errorf("Failed to encode track request: %v", err)
	}
	tr := tq.NewPOSTTask("/tracker/internal/queue", vr)
	if err := tq.Add(c, common.TrackerQueue, tr); err != nil {
		return fmt.Errorf("Failed to enqueue track request: %v", err)
	}
	return nil
}
