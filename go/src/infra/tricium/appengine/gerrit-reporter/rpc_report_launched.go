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

const (
	launchedMsg = "Tricium is analyzing the last uploaded patch set (run ID: %s)"
)

// GerritReporter represents the internal Tricium pRPC Gerrit reporter server.
type gerritReporter struct{}

var server = &gerritReporter{}

// ReportLaunched processes one report launched request.
func (r *gerritReporter) ReportLaunched(c context.Context, req *admin.ReportLaunchedRequest) (*admin.ReportLaunchedResponse, error) {
	logging.Infof(c, "[gerrit-reporter] ReportLaunched request (run ID: %d)", req.RunId)
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if err := reportLaunched(c, req, common.GerritServer); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to report launched to Gerrit: %v", err)
	}
	return &admin.ReportLaunchedResponse{}, nil
}

func reportLaunched(c context.Context, req *admin.ReportLaunchedRequest, gerrit common.GerritAPI) error {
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
	msg := fmt.Sprintf(launchedMsg, req.RunId)
	return gerrit.PostReviewMessage(c, reqs[0].GitRepo, reqs[0].GitRef, msg)
}
