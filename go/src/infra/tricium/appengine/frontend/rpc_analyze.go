// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"strconv"

	"github.com/golang/protobuf/proto"
	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	admin "infra/tricium/api/admin/v1"
	"infra/tricium/api/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
)

// TriciumServer represents the Tricium pRPC server.
type TriciumServer struct{}

// Server instance to use within this module/package.
var triciumServer = &TriciumServer{}

// Analyze processes one analysis request to Tricium.
//
// Launched a workflow customized to the project and listed paths.  The run ID
// in the response can be used to track the progress and results of the request
// via the Tricium UI.
func (r *TriciumServer) Analyze(c context.Context, req *tricium.TriciumRequest) (*tricium.TriciumResponse, error) {

	if req.Project == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing project")
	}
	if req.GitRef == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing git ref")
	}
	if len(req.Paths) == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing paths to analyze")
	}

	// TODO(emso): Verify that the project in the request is known.
	// TODO(emso): Verify that the user making the request has permission.
	// TODO(emso): Verify that there is no current run for this request (map hashed requests to run IDs).
	// TODO(emso): Read Git repo info from the configuration projects/ endpoint.
	repo := "https://chromium-review.googlesource.com/playground/gerrit-tricium"
	run := &track.Run{
		Received: clock.Now(c).UTC(),
		State:    track.Pending,
	}
	sr := &track.ServiceRequest{
		Project: req.Project,
		Paths:   req.Paths,
		GitRepo: repo,
		GitRef:  req.GitRef,
	}
	lr := &admin.LaunchRequest{
		Project: sr.Project,
		Paths:   sr.Paths,
		GitRepo: repo,
		GitRef:  sr.GitRef,
	}
	// This is a cross-group transaction because the key of run is
	// stored as the prent of service request, but the parent key
	// is retrieved after run has been stored.
	err := ds.RunInTransaction(c, func(c context.Context) error {
		// Add tracking entries for run and request.
		if err := ds.Put(c, run); err != nil {
			return err
		}
		sr.Parent = ds.KeyForObj(c, run)
		if err := ds.Put(c, sr); err != nil {
			return err
		}
		// Launch workflow, enqueue launch request.
		lr.RunId = run.ID
		t := tq.NewPOSTTask("/launcher/internal/queue", nil)
		b, err := proto.Marshal(lr)
		if err != nil {
			return err
		}
		t.Payload = b
		return tq.Add(c, common.LauncherQueue, t)
	}, &ds.TransactionOptions{XG: true})
	if err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to track and launch request: %v", err)
	}
	logging.Infof(c, "[frontend] Run ID: %s, key: %s", run.ID, ds.KeyForObj(c, run))
	return &tricium.TriciumResponse{
		RunId: strconv.FormatInt(run.ID, 10),
	}, nil
}
