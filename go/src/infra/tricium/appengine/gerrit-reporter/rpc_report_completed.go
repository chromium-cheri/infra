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
	completedMsg = "Tricium finished analyzing patch set (run ID: %s) and found %d results."
)

// ReportCompleted processes one report completed request.
func (r *gerritReporter) ReportCompleted(c context.Context, req *admin.ReportCompletedRequest) (*admin.ReportCompletedResponse, error) {
	logging.Infof(c, "[gerrit-reporter] ReportCompleted request (run ID: %d)", req.RunId)
	if req.RunId == 0 {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing run ID")
	}
	if err := reportCompleted(c, req, common.GerritServer); err != nil {
		return nil, grpc.Errorf(codes.Internal, "failed to report completed to Gerrit: %v", err)
	}
	return &admin.ReportCompletedResponse{}, nil
}

func reportCompleted(c context.Context, req *admin.ReportCompletedRequest, gerrit common.GerritAPI) error {
	// TODO(emso): get the Gerrit details for the run ID from the service request and the project config: gerrit host and ref
	// TODO(emso): connect to Gerrit and send SetReview request with the provided run ID and possibly a summary
	host := "..."
	ref := "..."
	n := 0
	msg := fmt.Sprintf(completedMsg, req.RunId, n)
	return gerrit.PostReviewMessage(c, host, ref, msg)

}
