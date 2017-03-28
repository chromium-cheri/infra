// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"strconv"
	"strings"

	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/track"
)

// Progress implements Tricium.Progress.
func (r *TriciumServer) Progress(c context.Context, req *tricium.ProgressRequest) (*tricium.ProgressResponse, error) {
	if req.RunId == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	runState, analyzerProgress, err := progress(c, req)
	if err != nil {
		logging.WithError(err).Errorf(c, "progress failed: %v", err)
		return nil, grpc.Errorf(codes.Internal, "failed to execute progress request")
	}
	logging.Infof(c, "[frontend] Analyzer progress: %v", analyzerProgress)
	return &tricium.ProgressResponse{
		State:            runState,
		AnalyzerProgress: analyzerProgress,
	}, nil
}

func progress(c context.Context, req *tricium.ProgressRequest) (tricium.State, []*tricium.AnalyzerProgress, error) {
	runID, err := strconv.ParseInt(req.RunId, 10, 64)
	if err != nil {
		logging.WithError(err).Errorf(c, "failed to parse run ID: %s", req.RunId)
		return tricium.State_PENDING, nil, err
	}
	run := &track.Run{ID: runID}
	if err := ds.Get(c, run); err != nil {
		logging.WithError(err).Errorf(c, "failed to read run entry, run ID: %s", req.RunId)
		return tricium.State_PENDING, nil, err
	}
	runKey := ds.NewKey(c, "Run", "", runID, nil)
	var analyzers []*track.AnalyzerInvocation
	q := ds.NewQuery("AnalyzerInvocation").Ancestor(runKey)
	if err := ds.GetAll(c, q, &analyzers); err != nil {
		logging.WithError(err).Errorf(c, "failed to read analyzer invocations, run ID: %s", req.RunId)
		return tricium.State_PENDING, nil, err
	}
	var workers []*track.WorkerInvocation
	q = ds.NewQuery("WorkerInvocation").Ancestor(runKey)
	if err := ds.GetAll(c, q, &workers); err != nil {
		logging.WithError(err).Errorf(c, "failed to read worker invocations, run ID: %s", req.RunId)
		return tricium.State_PENDING, nil, err
	}
	res := []*tricium.AnalyzerProgress{}
	for _, w := range workers {
		res = append(res, &tricium.AnalyzerProgress{
			Analyzer:          extractAnalyzerName(w.Name),
			Platform:          w.Platform,
			State:             w.State,
			NbrResultComments: int32(w.NbrResultComments),
		})
	}
	return run.State, res, nil
}

func extractAnalyzerName(worker string) string {
	parts := strings.SplitN(worker, "_", 2)
	if len(parts) == 0 {
		return worker
	}
	return parts[0]
}
