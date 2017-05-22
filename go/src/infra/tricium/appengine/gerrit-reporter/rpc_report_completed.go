// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"bytes"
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
	completedMsg = "Tricium finished analyzing patch set and found %d results (run ID: %d)."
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
	var analyzers []*track.AnalyzerInvocation
	if err := ds.GetAll(c, ds.NewQuery("AnalyzerInvocation").Ancestor(runKey), &analyzers); err != nil {
		return fmt.Errorf("failed to retrieve analyzer invocations: %v", err)
	}
	n := 0
	var buf bytes.Buffer
	for _, a := range analyzers {
		n += a.NumResultComments
		buf.WriteString(fmt.Sprintf("  %s: %d\n", a.Name, a.NumResultComments))
	}
	msg := fmt.Sprintf("%s\n%s", fmt.Sprintf(completedMsg, n, req.RunId), buf.String())
	return gerrit.PostReviewMessage(c, reqs[0].GitRepo, reqs[0].GitRef, msg)
}
