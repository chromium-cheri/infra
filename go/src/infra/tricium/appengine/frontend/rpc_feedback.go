// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"time"

	"go.chromium.org/luci/common/logging"

	"golang.org/x/net/context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"

	"infra/tricium/api/v1"
)

const longForm = "Jan 2, 2006 at 3:04pm (MST)"

// Feedback processes one feedback request to Tricium.
func (r *TriciumServer) Feedback(c context.Context, req *tricium.FeedbackRequest) (*tricium.FeedbackResponse, error) {
	stime, etime, err := validateFeedbackRequest(c, req)
	if err != nil {
		return nil, err
	}
	count, issues, err := feedback(c, analyzer, req.Category, stime, etime)
	if err != nil {
		logging.WithError(err).Errorf(c, "feedback failed: %v", err)
		return nil, grpc.Errorf(codes.Internal, "failed to execute feedback request")
	}
	logging.Infof(c, "[frontend] Feedback, analyzer: %q, categoyr: %q, not useful reports: %d, issues: %s",
		req.Analyzer, req.Category, count, issues)
	return &tricium.FeedbackResponse{NotUsefulReports: int32(count), Issues: issues}, nil
}

func validateFeedbackRequest(c context.Context, req *tricium.FeedbackRequest) (time.Time, time.Time, error) {
	stime := time.Unix(0, 0) // beginning of Unix time
	etime := time.Now()
	var err error
	if req.Analyzer == "" {
		msg := "missing 'analyzer' field in Feedback request"
		logging.Errorf(c, msg)
		return stime, etime, grpc.Errorf(codes.InvalidArgument, msg)
	}
	if req.StartTime != "" {
		stime, err = time.Parse(longForm, req.StartTime)
		if err != nil {
			msg := "failed to parse 'start_time' field in Feedback request"
			logging.Errorf(c, msg)
			return stime, etime, grpc.Errorf(codes.InvalidArgument, msg)
		}
	}
	if req.EndTime != "" {
		etime, err = time.Parse(longForm, req.EndTime)
		if err != nil {
			msg := "failed to parse 'end_time' field in Feedback request"
			logging.Errorf(c, msg)
			return stime, etime, grpc.Errorf(codes.InvalidArgument, msg)
		}
	}
	if etime.Before(stime) {
		msg := "end_time is before start_time in Feedback request"
		logging.Errorf(c, msg)
		return stime, etime, grpc.Errorf(codes.InvalidArgument, msg)
	}
	return stime, etime, nil
}

func feedback(c context.Context, analyzer, category string, stime, etime time.Time) (int, []string, error) {
	// TODO(emso): get all feedback for analyzer and category + include start and end time
	return 0, nil, nil
}
