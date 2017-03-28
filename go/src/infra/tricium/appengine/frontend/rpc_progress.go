// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/track"
)

// Progress processes one progress request to Tricium.
func (r *TriciumServer) Progress(c context.Context, req *tricium.ProgressRequest) (*tricium.ProgressResponse, error) {
	if req.RunId == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	ap, err := progress(c, req)
	if err != nil {
		logging.WithError(err).Errorf(c, "progress failed: %v", err)
		return nil, grpc.Errorf(codes.Internal, "failed to execute progress request")
	}
	logging.Infof(c, "[frontend] Analyzer progress: %v", ap)
	return &tricium.ProgressResponse{AnalyzerProgress: ap}, nil
}

func progress(c context.Context, req *tricium.ProgressRequest) ([]*tricium.AnalyzerProgress, error) {
	var run *track.Run
	runKey := ds.NewKey(c, "Run", "", req.RunId, nil)
	if err := ds.Get(c, runKey, run); err != nil {
		logging.WithError(err).Errorf(c, "failed to read run entry, run ID: %s", req.RunId)
		return nil, err
	}
	var analyzers []*track.AnalyzerInvocation
	q := ds.NewQuery("AnalyzerInvocation").Ancestor(runKey)
	if err := ds.GetAll(c, q, &analyzers); err != nil {
		logging.WithError(err).Errorf(c, "failed to read analyzer invocations, run ID: %s", req.RunId)
		return nil, err
	}
	var workers []*track.WorkerInvocation
	q = ds.NewQuery("WorkerInvocation").Ancestor(runKey)
	if err := ds.GetAll(c, q, &workers); err != nil {
		logging.WithError(err).Errorf(c, "failed to read worker invocations, run ID: %s", req.RunId)
		return nil, err
	}

	// TODO(emso): return run state and analyzer/worker state
	logging.Infof(c, "[frontend] progress for run: %v, analyzers: %v, workers: %v", run, analyzers, workers)

	return []*tricium.AnalyzerProgress{}, nil
}
