// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"testing"

	"github.com/golang/protobuf/jsonpb"
	. "github.com/smartystreets/goconvey/convey"
	ds "go.chromium.org/gae/service/datastore"
	tq "go.chromium.org/gae/service/taskqueue"

	tricium "infra/tricium/api/v1"
	"infra/tricium/appengine/common"
	"infra/tricium/appengine/common/track"
	"infra/tricium/appengine/common/triciumtest"
)

func TestReportNotUseful(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()
		commentID := "7ef59cda-183c-48b3-8343-d9036a7f1419"
		functionName := "Spacey"
		platform := tricium.Platform_UBUNTU

		// Add comment entity with ancestors:
		// AnalyzeRequest>WorkflowRun>FunctionRun>WorkerRun>Comment>CommentFeedback
		request := &track.AnalyzeRequest{}
		So(ds.Put(ctx, request), ShouldBeNil)
		run := &track.WorkflowRun{ID: 1, Parent: ds.KeyForObj(ctx, request)}
		So(ds.Put(ctx, run), ShouldBeNil)
		function := &track.FunctionRun{
			ID:                functionName,
			Parent:            ds.KeyForObj(ctx, run),
			Owner:             "qyearsley@chromium.org",
			MonorailComponent: "Infra>Platform>Tricium",
		}
		So(ds.Put(ctx, function), ShouldBeNil)
		worker := &track.WorkerRun{
			ID:     fmt.Sprintf("%s_%s", functionName, platform),
			Parent: ds.KeyForObj(ctx, function),
		}
		So(ds.Put(ctx, worker), ShouldBeNil)
		json, err := (&jsonpb.Marshaler{}).MarshalToString(&tricium.Data_Comment{
			Path:      "dir/file.txt",
			Message:   "comment message",
			StartLine: 4,
		})
		So(err, ShouldBeNil)
		comment := &track.Comment{
			UUID:      commentID,
			Comment:   []byte(json),
			Parent:    ds.KeyForObj(ctx, worker),
			Platforms: 1,
		}
		So(ds.Put(ctx, comment), ShouldBeNil)
		feedback := &track.CommentFeedback{ID: 1, Parent: ds.KeyForObj(ctx, comment)}
		So(ds.Put(ctx, feedback), ShouldBeNil)

		Convey("Single request for known comment increments count", func() {
			request := &tricium.ReportNotUsefulRequest{CommentId: commentID}
			response, err := server.ReportNotUseful(ctx, request)
			So(err, ShouldBeNil)
			So(response, ShouldResemble, &tricium.ReportNotUsefulResponse{
				Owner:             "qyearsley@chromium.org",
				MonorailComponent: "Infra>Platform>Tricium",
			})
			So(ds.Get(ctx, feedback), ShouldBeNil)
			So(feedback.NotUsefulReports, ShouldEqual, 1)

			Convey("A successful request also sends a row to BQ", func() {
				So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.FeedbackEventsQueue]), ShouldEqual, 1)
			})
		})

		Convey("Request for unknown comment gives error", func() {
			request := &tricium.ReportNotUsefulRequest{CommentId: "abcdefg"}
			response, err := server.ReportNotUseful(ctx, request)
			So(err, ShouldNotBeNil)
			So(response, ShouldBeNil)
			So(ds.Get(ctx, feedback), ShouldBeNil)
			So(feedback.NotUsefulReports, ShouldEqual, 0)

			Convey("An unsuccessful request sends no row to BQ", func() {
				So(len(tq.GetTestable(ctx).GetScheduledTasks()[common.FeedbackEventsQueue]), ShouldEqual, 0)
			})
		})

		Convey("Request with no comment gives error", func() {
			request := &tricium.ReportNotUsefulRequest{}
			response, err := server.ReportNotUseful(ctx, request)
			So(err, ShouldNotBeNil)
			So(response, ShouldBeNil)
			So(ds.Get(ctx, feedback), ShouldBeNil)
			So(feedback.NotUsefulReports, ShouldEqual, 0)
		})

		Convey("Two requests increment twice and have the same response", func() {
			request := &tricium.ReportNotUsefulRequest{CommentId: commentID}
			response, err := server.ReportNotUseful(ctx, request)
			So(err, ShouldBeNil)
			So(response, ShouldResemble, &tricium.ReportNotUsefulResponse{
				Owner:             "qyearsley@chromium.org",
				MonorailComponent: "Infra>Platform>Tricium",
			})
			response, err = server.ReportNotUseful(ctx, request)
			So(err, ShouldBeNil)
			So(response, ShouldResemble, &tricium.ReportNotUsefulResponse{
				Owner:             "qyearsley@chromium.org",
				MonorailComponent: "Infra>Platform>Tricium",
			})
			So(ds.Get(ctx, feedback), ShouldBeNil)
			So(feedback.NotUsefulReports, ShouldEqual, 2)
		})
	})
}

func TestCommentFetchingFunctions(t *testing.T) {
	Convey("Test Environment", t, func() {
		ctx := triciumtest.Context()

		// Add a request with no Gerrit details; it will not be fetched.
		So(ds.Put(ctx, &track.AnalyzeRequest{ID: 11}), ShouldBeNil)
		// Add two requests for the same CL.
		So(ds.Put(ctx, &track.AnalyzeRequest{
			ID:           22,
			GitRef:       "refs/changes/99/99/1",
			GerritHost:   "example.com",
			GerritChange: "p~master~I2222",
		}), ShouldBeNil)
		So(ds.Put(ctx, &track.AnalyzeRequest{
			ID:           23,
			GitRef:       "refs/changes/99/99/2",
			GerritHost:   "example.com",
			GerritChange: "p~master~I2222",
		}), ShouldBeNil)
		// And one more request with the same change ID but different host.
		So(ds.Put(ctx, &track.AnalyzeRequest{
			ID:           33,
			GitRef:       "refs/changes/99/99/1",
			GerritHost:   "other.test",
			GerritChange: "p~master~I2222",
		}), ShouldBeNil)

		Convey("A non-existent change has no runs", func() {
			keys, err := fetchRequestKeysByChange(ctx, "none.test", "none~m~Iabcd")
			So(len(keys), ShouldEqual, 0)
			So(err, ShouldBeNil)
		})

		Convey("No runs match if there are no Gerrit details", func() {
			keys, err := fetchRequestKeysByChange(ctx, "none.test", "")
			So(len(keys), ShouldEqual, 0)
			So(err, ShouldBeNil)
		})

		Convey("Two keys is fetched for a change with two runs", func() {
			keys, err := fetchRequestKeysByChange(ctx, "example.com", "p~master~I2222")
			So(len(keys), ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("One key is fetched for a change with one runs", func() {
			keys, err := fetchRequestKeysByChange(ctx, "other.test", "p~master~I2222")
			So(len(keys), ShouldEqual, 1)
			So(err, ShouldBeNil)
		})

		// In addition to the runs, add some comments and comment feedback.
		// In this example, run 22 has comments, some of which have not useful feedback.
		// Run 23 (same CL, different run ) has one comment with not useful feedback.
		run22WorkerKey := ds.MakeKey(
			ctx, "AnalyzeRequest", 22, "WorkflowRun", 1,
			"FunctionRun", "Foo", "WorkerRun", "Foo_UBUNTU")

		c1 := &track.Comment{Parent: run22WorkerKey, Category: "Foo/C1"}
		So(ds.Put(ctx, c1), ShouldBeNil)
		c1Key := ds.KeyForObj(ctx, c1)
		So(ds.Put(ctx, &track.CommentFeedback{Parent: c1Key, ID: 1, NotUsefulReports: 1}), ShouldBeNil)

		c2 := &track.Comment{Parent: run22WorkerKey, Category: "Foo/C2"}
		So(ds.Put(ctx, c2), ShouldBeNil)
		c2Key := ds.KeyForObj(ctx, c2)
		So(ds.Put(ctx, &track.CommentFeedback{Parent: c2Key, ID: 1, NotUsefulReports: 2}), ShouldBeNil)

		c3 := &track.Comment{Parent: run22WorkerKey, Category: "Foo/C3"}
		So(ds.Put(ctx, c3), ShouldBeNil)
		c3Key := ds.KeyForObj(ctx, c3)
		So(ds.Put(ctx, &track.CommentFeedback{Parent: c3Key, ID: 1, NotUsefulReports: 0}), ShouldBeNil)

		run23WorkerKey := ds.MakeKey(
			ctx, "AnalyzeRequest", 23, "WorkflowRun", 1,
			"FunctionRun", "Foo", "WorkerRun", "Foo_UBUNTU")

		c4 := &track.Comment{Parent: run23WorkerKey, Category: "Foo/C4"}
		So(ds.Put(ctx, c4), ShouldBeNil)
		c4Key := ds.KeyForObj(ctx, c4)
		So(ds.Put(ctx, &track.CommentFeedback{Parent: c4Key, ID: 1, NotUsefulReports: 1}), ShouldBeNil)

		Convey("No CommentFeedback keys fetched for empty input", func() {
			keys, err := fetchAllCommentFeedback(ctx, nil)
			So(len(keys), ShouldEqual, 0)
			So(err, ShouldBeNil)
		})

		Convey("No CommentFeedback keys fetched for run with no comments", func() {
			keys, err := fetchAllCommentFeedback(ctx, []*ds.Key{ds.MakeKey(ctx, "AnalyzeRequest", 33)})
			So(len(keys), ShouldEqual, 0)
			So(err, ShouldBeNil)
		})

		Convey("Two CommentFeedback keys fetched for run with two comments", func() {
			keys, err := fetchAllCommentFeedback(ctx, []*ds.Key{ds.MakeKey(ctx, "AnalyzeRequest", 22)})
			// Comments c1 and c2 have "not useful" feedback.
			So(len(keys), ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("One CommentFeedback key fetched for run with one comment", func() {
			keys, err := fetchAllCommentFeedback(ctx, []*ds.Key{ds.MakeKey(ctx, "AnalyzeRequest", 23)})
			So(len(keys), ShouldEqual, 1)
			So(err, ShouldBeNil)
		})

		Convey("Three CommentFeedback keys for both of those runs together", func() {
			keys, err := fetchAllCommentFeedback(ctx, []*ds.Key{
				ds.MakeKey(ctx, "AnalyzeRequest", 22),
				ds.MakeKey(ctx, "AnalyzeRequest", 23),
			})
			So(len(keys), ShouldEqual, 3)
			So(err, ShouldBeNil)
		})
	})
}
