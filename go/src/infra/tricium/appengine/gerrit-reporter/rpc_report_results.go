// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"fmt"

	ds "github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
)

// ReportResults processes one report results request.
func (r *gerritReporter) ReportResults(c context.Context, req *admin.ReportResultsRequest) (*admin.ReportResultsResponse, error) {
	logging.Debugf(c, "[gerrit-reporter] ReportResults request (run ID: %d)", req.RunId)
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if err := reportResults(c, req, common.GerritServer); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to report results to Gerrit: %v", err)
	}
	return &admin.ReportResultsResponse{}, nil
}

func reportResults(c context.Context, req *admin.ReportResultsRequest, gerrit common.GerritAPI) error {
	// The Git repo and ref in the service request should correspond to the Gerrit
	// repo for the project. This request is typically done by the Gerrit poller.
	request := &track.AnalyzeRequest{ID: req.RunId}
	if err := ds.Get(c, request); err != nil {
		return fmt.Errorf("failed to get AnalyzeRequest entity (ID: %s): %v", req.RunId, err)
	}
	run := &track.WorkflowRun{ID: req.RunId, Parent: ds.KeyForObj(c, request)}
	if err := ds.Get(c, run); err != nil {
		return fmt.Errorf("failed to get WorkflowRun entity (ID: %s): %v", req.RunId, err)
	}
	runKey := ds.KeyForObj(c, run)
	analyzerKey := ds.NewKey(c, "AnalyzerRun", req.Analyzer, 0, runKey)
	var comments []*track.Comment
	if err := ds.GetAll(c, ds.NewQuery("Comment").Ancestor(analyzerKey), &comments); err != nil {
		return fmt.Errorf("failed to retrieve comments: %v", err)
	}
	return gerrit.PostRobotComments(c, request.GitRepo, request.GerritChange, request.GerritRevision, req.RunId, comments)
}
