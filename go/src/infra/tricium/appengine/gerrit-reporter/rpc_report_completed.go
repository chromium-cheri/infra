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

// ReportCompleted implements the admin.Reporter interface.
func (r *gerritReporter) ReportCompleted(c context.Context, req *admin.ReportCompletedRequest) (*admin.ReportCompletedResponse, error) {
	logging.Debugf(c, "[gerrit-reporter] ReportCompleted request (run ID: %d)", req.RunId)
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
	run := track.Run{ID: req.RunId}
	if err := ds.Get(c, &run); err != nil {
		return fmt.Errorf("failed to retrieve run entry (ID: %s): %v", req.RunId, err)
	}
	runKey := ds.NewKey(c, "Run", "", req.RunId, nil)
	var analyzers []*track.AnalyzerInvocation
	if err := ds.GetAll(c, ds.NewQuery("AnalyzerInvocation").Ancestor(runKey), &analyzers); err != nil {
		return fmt.Errorf("failed to retrieve analyzer invocations: %v", err)
	}
	n := 0
	var buf bytes.Buffer
	for _, a := range analyzers {
		n += a.NumComments
		buf.WriteString(fmt.Sprintf("  %s: %d\n", a.Name, a.NumComments))
	}
	msg := fmt.Sprintf("%s\n%s", fmt.Sprintf("Tricium finished analyzing patch set and found %d results (run ID: %d).", n, req.RunId), buf.String())
	return gerrit.PostReviewMessage(c, run.GitRepo, run.GerritChange, run.GerritRevision, msg)
}
