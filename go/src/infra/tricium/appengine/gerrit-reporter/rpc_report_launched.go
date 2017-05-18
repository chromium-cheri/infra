// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"fmt"

	"github.com/luci/luci-go/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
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
	// TODO(emso): get the Gerrit details for the run ID from the service request and the project config: gerrit host and ref
	host := "..."
	ref := "..."
	msg := fmt.Sprintf(launchedMsg, req.RunId)
	return gerrit.PostReviewMessage(c, host, ref, msg)
}
