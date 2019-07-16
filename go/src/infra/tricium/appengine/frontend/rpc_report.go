// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"sync"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/ptypes"
	ds "go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/bq"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/sync/parallel"
	"go.chromium.org/luci/grpc/grpcutil"

	apibq "infra/tricium/api/bigquery"
	tricium "infra/tricium/api/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
)

// ReportNotUseful processes one report not useful request to Tricium.
func (r *TriciumServer) ReportNotUseful(c context.Context, req *tricium.ReportNotUsefulRequest) (res *tricium.ReportNotUsefulResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(c, err)
	}()
	logging.Fields{
		"commentID": req.CommentId,
	}.Infof(c, "Request received.")
	if err = validateReportRequest(c, req); err != nil {
		return nil, err
	}
	response, err := reportNotUseful(c, req.CommentId)
	if err != nil {
		return nil, errors.Annotate(err, "report not useful request failed").
			Tag(grpcutil.InternalTag).Err()
	}
	return response, nil
}

func validateReportRequest(c context.Context, req *tricium.ReportNotUsefulRequest) error {
	if req.CommentId == "" {
		return errors.New("missing comment_id", grpcutil.InvalidArgumentTag)
	}
	return nil
}

func reportNotUseful(c context.Context, commentID string) (*tricium.ReportNotUsefulResponse, error) {
	comment, err := getCommentByID(c, commentID)
	if err != nil {
		return nil, err
	}

	if err = incrementCount(c, comment); err != nil {
		return nil, err
	}

	if err = streamToBigQuery(c, comment); err != nil {
		return nil, err
	}

	// The ancestor FunctionRun should contain an owner and component.
	f, err := getFunctionRun(c, comment)
	if err != nil {
		// Even if we fail to get the functionRun, we have still
		// successfully incremented the not useful count already.
		logging.WithError(err).Warningf(c, "Failed to get FunctionRun.")
		return &tricium.ReportNotUsefulResponse{}, nil
	}

	return &tricium.ReportNotUsefulResponse{
		Owner:             f.Owner,
		MonorailComponent: f.MonorailComponent,
	}, nil
}

func getCommentByID(c context.Context, id string) (*track.Comment, error) {
	var comments []*track.Comment
	if err := ds.GetAll(c, ds.NewQuery("Comment").Eq("UUID", id), &comments); err != nil {
		return nil, errors.Annotate(err, "failed to get Comment").Err()
	}
	if len(comments) == 0 {
		return nil, errors.Reason("zero comments with UUID %q", id).Err()
	}
	if len(comments) > 1 {
		return nil, errors.Reason("multiple comments with UUID %q", id).Err()
	}
	return comments[0], nil
}

func incrementCount(c context.Context, comment *track.Comment) error {
	feedback := &track.CommentFeedback{ID: 1, Parent: ds.KeyForObj(c, comment)}
	if err := ds.Get(c, feedback); err != nil {
		return errors.Annotate(err, "failed to get CommentFeedback").Err()
	}
	// TODO(qyearsley): Add protection against multiple clicks by one user.
	feedback.NotUsefulReports++
	if err := ds.Put(c, feedback); err != nil {
		return errors.Annotate(err, "failed to store CommentFeedback").Err()
	}
	return nil
}

// streamToBigQuery adds an event row for the event of the not useful report.
func streamToBigQuery(c context.Context, comment *track.Comment) error {
	// The time used is the current time, but this time is not recorded in
	// datastore anywhere. Ideally the time used here should also be recorded
	// in datastore so that the data in BQ can be determined from datastore.
	// See crbug.com/943633.
	message := &tricium.Data_Comment{}
	if err := jsonpb.UnmarshalString(string(comment.Comment), message); err != nil {
		return errors.Annotate(err, "failed to unmarshal comment message").Err()
	}
	event := &apibq.FeedbackEvent{
		Type:     apibq.FeedbackEvent_NOT_USEFUL,
		Time:     ptypes.TimestampNow(),
		Comments: []*tricium.Data_Comment{message},
	}
	if err := common.EventsLog.Insert(c, &bq.Row{Message: event}); err != nil {
		return errors.Annotate(err, "failed in add row to bqlog.Log").Err()
	}
	return nil
}

// getFunctionRun returns the FunctionRun ancestor of a comment.
func getFunctionRun(c context.Context, comment *track.Comment) (*track.FunctionRun, error) {
	commentKey := ds.KeyForObj(c, comment)
	functionKey := commentKey.Parent().Parent()
	function := &track.FunctionRun{
		ID:     functionKey.StringID(),
		Parent: functionKey.Parent(),
	}
	err := ds.Get(c, function)
	return function, err
}

// fetchCommentsWithNotUsefulFeedback fetches all comments for a given CL that
// have had not-useful feedback.
func fetchCommentsWithNotUsefulFeedback(c context.Context, host, change string) ([]*track.Comment, error) {
	arKeys, err := fetchRequestKeysByChange(c, host, change)
	if err != nil {
		return nil, err
	}
	cfKeys, err := fetchAllCommentFeedback(c, arKeys)
	if err != nil {
		return nil, err
	}
	var comments []*track.Comment
	for _, k := range cfKeys {
		comments = append(comments, &track.Comment{
			Parent: k.Parent().Parent(),
			ID:     k.Parent().IntID(),
		})
	}
	err = ds.Get(c, comments)
	return comments, err
}

// fetchRequestKeysByChange returns keys for all AnalyzeRequest entities that
// are for one particular CL.
func fetchRequestKeysByChange(c context.Context, host, change string) ([]*ds.Key, error) {
	// If an empty string is passed, there is no Gerrit change to match.
	if host == "" || change == "" {
		logging.Warningf(c, "Unexpectedly got empty host or change.")
		return nil, nil
	}
	q := ds.NewQuery("AnalyzeRequest").Eq("GerritHost", host).Eq("GerritChange", change)
	var keys []*ds.Key
	if err := ds.GetAll(c, q.KeysOnly(true), &keys); err != nil {
		logging.WithError(err).Errorf(c, "Failed to get AnalyzeRequest keys.")
		return nil, err
	}
	return keys, nil
}

// FetchAllCommentFeedback fetches keys of CommentFeedback entities
// that have at least one "not useful" report.
//
// This does multiple ancestor queries in parallel for some number of
// AnalyzeRequest keys, and returns the keys of all CommentFeedback entities
// with "not useful" reports.
func fetchAllCommentFeedback(c context.Context, arKeys []*ds.Key) ([]*ds.Key, error) {
	// There will be multiple queries running in different goroutines, and
	// appending them to a slice is not threadsafe; one way to handle this
	// is to hold a lock while adding results to the slice.
	var mux sync.Mutex
	var cfKeys []*ds.Key
	err := parallel.FanOutIn(func(taskC chan<- func() error) {
		for _, arKey := range arKeys {
			ancestor := arKey // Declare a new variable for the closure below.
			taskC <- func() error {
				ks := []*ds.Key{}
				q := ds.NewQuery("CommentFeedback").Ancestor(ancestor).Gt("NotUsefulReports", 0)
				err := ds.GetAll(c, q.KeysOnly(true), &ks)
				mux.Lock()
				for _, k := range ks {
					cfKeys = append(cfKeys, k)
				}
				mux.Unlock()
				return err
			}
		}
	})
	if err != nil {
		return nil, errors.Annotate(err, "failed to fetch CommentFeedback keys").Err()
	}
	return cfKeys, nil
}
