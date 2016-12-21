// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/go-querystring/query"
	ds "github.com/luci/gae/service/datastore"
	tq "github.com/luci/gae/service/taskqueue"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/pipeline"
	"infra/tricium/appengine/common/track"
)

// TriciumServer represents the Tricium pRPC server.
type TriciumServer struct{}

// Analyze processes one analysis request to Tricium.
//
// Launched a workflow customized to the project and listed paths.  The run ID
// in the response can be used to track the progress and results of the request
// via the Tricium UI.
func (r *TriciumServer) Analyze(c context.Context, req *tricium.TriciumRequest) (*tricium.TriciumResponse, error) {
	logging.Infof(c, "[frontend] Received Analyze request (project: %s, Git ref: %s)", req.Project, req.GitRef)

	// TODO(emso): Verify that the project in the request is known.
	// TODO(emso): Verify that the user making the request has permission.
	// TODO(emso): Verify that there is no current run for this request (map hashed requests to run IDs).

	// TODO(emso): Read Git repo info from the configuration projects/ endpoint.
	repo := "https://chromium-review.googlesource.com/playground/gerrit-tricium"

	err := ds.RunInTransaction(c, func(c context.Context) error {
		// Create run entry.
		run := &track.Run{
			Received: time.Now(),
			State:    track.Pending,
		}
		req := &track.ServiceRequest{
			Project: req.Project,
			Path:    req.Paths,
			GitRepo: repo,
			GitRef:  req.GitRef,
		}
		runKey := ds.NewIncompleteKeys(c, 1, "Run", nil)[0]
		if err := ds.Put(c, runKey, run); err != nil {
			return fmt.Errorf("failed to add run entry: %v", err)
		}
		reqKey := ds.NewKey(c, "ServiceRequest", "", 0, runKey)
		if err := ds.Put(c, reqKey, req); err != nil {
			return fmt.Errorf("failed to add service request entry: %v", err)
		}
		// Launch workflow, enqueue launch request.
		rl := pipeline.LaunchRequest{
			RunID:   runKey.IntID(),
			Project: req.Project,
			Path:    req.Path,
			GitRepo: repo,
			GitRef:  req.GitRef,
		}
		vl, err := query.Values(rl)
		if err != nil {
			return errors.New("failed to encode launch request")
		}
		tl := tq.NewPOSTTask("/launcher/internal/queue", vl)
		if err := tq.Add(c, "launcher-queue", tl); err != nil {
			return fmt.Errorf("failed to enqueue launch request: %v", err)
		}
		return nil
	}, nil)
	if err != nil {
		return &tricium.TriciumResponse{ErrorCode: tricium.ErrorCode_TRICIUM_ERROR}, fmt.Errorf("failed to track and launch request: %v", err)
	}
	return &tricium.TriciumResponse{ErrorCode: tricium.ErrorCode_SUCCESS}, nil
}
