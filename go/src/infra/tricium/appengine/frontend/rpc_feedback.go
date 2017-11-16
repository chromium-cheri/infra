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

// Feedback processes one feedback request to Tricium.
func (r *TriciumServer) Feedback(c context.Context, req *tricium.FeedbackRequest) (*tricium.FeedbackResponse, error) {
	if req.Analyzer == "" {
		return nil, grpc.Errorf(codes.InvalidArgument, "missing analyzer name")
	}
	//TODO(emso): process start and end time and include in feedback call
	count, issues, err := feedback(c, analyzer, req.Category)
	if err != nil {
		logging.WithError(err).Errorf(c, "feedback failed: %v", err)
		return nil, grpc.Errorf(codes.Internal, "failed to execute feedback request")
	}
	logging.Infof(c, "[frontend] Feedback, analyzer: %q, categoyr: %q, not useful reports: %d, issues: %s",
		req.Analyzer, req.Category, count, issues)
	return &tricium.FeedbackResponse{NotUsefulReports: count, Issues: issues}, nil
}

func feedback(c context.Context, analyzer, category string) (int, []string, error) {
	// TODO(emso): get all feedback for analyzer and category + include start and end time
	return 0, nil, nil
}
