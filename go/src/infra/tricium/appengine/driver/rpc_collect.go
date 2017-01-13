// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package driver

import (
	"fmt"

	"golang.org/x/net/context"

	"github.com/golang/protobuf/proto"
	"github.com/google/go-querystring/query"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/logging"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/pipeline"
)

// Collect processes one collect request to the Tricium driver.
func (*driverServer) Collect(c context.Context, req *admin.CollectRequest) (*admin.CollectResponse, error) {
	logging.Infof(c, "[driver]: Received collect request (run ID: %d, worker: %s)", req.RunId, req.Worker)
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if req.Worker == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing worker name")
	}
	if req.IsolatedInputHash == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing isolated input hash")
	}
	if err := collect(c, req, &common.DatastoreConfigProvider{}); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to trigger worker: %v", err)
	}
	return &admin.CollectResponse{}, nil
}

func collect(c context.Context, req *admin.CollectRequest, wp common.WorkflowProvider) error {
	wf, err := wp.ReadConfigForRun(c, req.RunId)
	if err != nil {
		return fmt.Errorf("failed to read workflow config: %v", err)
	}
	// TODO(emso): Collect results from swarming task, getting actual isolated output and exit code.
	isolatedOutput := "abcdefg"
	exitCode := 0
	// Report progress, enqueue reporter request, marking worker as launched.
	rr := pipeline.TrackRequest{
		Kind:           pipeline.TrackWorkerDone,
		RunID:          req.RunId,
		Worker:         req.Worker,
		IsolatedOutput: isolatedOutput,
		ExitCode:       exitCode,
	}
	vr, err := query.Values(rr)
	if err != nil {
		return fmt.Errorf("failed to encode track request: %v", err)
	}
	tr := tq.NewPOSTTask("/tracker/internal/queue", vr)
	if err := tq.Add(c, common.TrackerQueue, tr); err != nil {
		return fmt.Errorf("failed to enqueue track request: %v", err)
	}
	// TODO(emso): Massage actual isolated output to isolated input for successors.
	isolatedInput := "abcdefg"
	// Enqueue trigger requests for successors.
	for _, worker := range successorWorkers(req.Worker, wf) {
		b, err := proto.Marshal(&admin.TriggerRequest{
			RunId:             req.RunId,
			IsolatedInputHash: isolatedInput,
			Worker:            worker,
		})
		if err != nil {
			return fmt.Errorf("failed to marshal successor trigger request: %v", err)
		}
		t := tq.NewPOSTTask("/driver/internal/trigger", nil)
		t.Payload = b
		if err := tq.Add(c, common.DriverQueue, t); err != nil {
			return fmt.Errorf("failed to enqueue collect request: %v", err)
		}
	}
	return nil
}

func successorWorkers(cw string, wf *admin.Workflow) []string {
	for _, w := range wf.Workers {
		if w.Name == cw {
			return w.Next
		}
	}
	return nil
}
