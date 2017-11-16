// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"encoding/json"
	"fmt"
	"strconv"

	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/v1"
	"infra/tricium/appengine/common/track"
)

// ReportNotUseful processes one report not useful request to Tricium.
func (r *TriciumServer) ReportNotUseful(c context.Context, req *tricium.ReportNotUsefulRequest) (*tricium.ReportNotUsefulResponse, error) {
	if req.CommentID == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing comment ID")
	}
	issue, err := report(c, req.CommentID, req.MoreInfo)
	if err != nil {
		logging.WithError(err).Errorf(c, "report not useful failed: %v", err)
		return nil, grpc.Errorf(codes.Internal, "failed to process report not useful request")
	}
	logging.Infof(c, "[frontend] Report not useful, comment ID: %q, issue: %s", req.CommentID, issue)
	return &tricium.ReportNotUsefulResponse{Issue: issue}, nil
}

func report(c context.Context, commentID, info string) (string, error) {
	// TODO(emso): find comment and add not useful feedback, if more info report issue and return URL
	return "", nil
}
