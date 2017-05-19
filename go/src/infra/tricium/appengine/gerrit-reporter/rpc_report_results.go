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
	logging.Infof(c, "[gerrit-reporter] ReportResults request (run ID: %d)", req.RunId)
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
	runKey := ds.NewKey(c, "Run", "", req.RunId, nil)
	var reqs []*track.ServiceRequest
	if err := ds.GetAll(c, ds.NewQuery("ServiceRequest").Ancestor(runKey), &reqs); err != nil {
		return fmt.Errorf("failed to retrieve service request: %v", err)
	}
	if len(reqs) != 1 {
		return fmt.Errorf("bad number of tracked service requests for run ID: %d, num requests: %d", req.RunId, len(reqs))
	}
	analyzerKey := ds.NewKey(c, "AnalyzerInvocation", req.Analyzer, 0, runKey)
	var comments []*track.ResultComment
	if err := ds.GetAll(c, ds.NewQuery("ResultComment").Ancestor(analyzerKey), &comments); err != nil {
		return fmt.Errorf("failed to retrieve result comments: %v", err)
	}
	return gerrit.PostRobotComments(c, reqs[0].GitRepo, reqs[0].GitRef, comments)
}
