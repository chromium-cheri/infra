// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"testing"

	ds "github.com/luci/gae/service/datastore"
	. "github.com/smartystreets/goconvey/convey"

	"golang.org/x/net/context"

	"infra/tricium/api/admin/v1"
	trit "infra/tricium/appengine/common/testing"
	"infra/tricium/appengine/common/track"
)

var lastMsg = ""
var lastComments []*track.ResultComment

type mockGerritAPI struct {
}

func (m mockGerritAPI) PostReviewMessage(c context.Context, host, ref, msg string) error {
	lastMsg = msg
	return nil
}
func (mockGerritAPI) PostRobotComments(c context.Context, host, ref string, comments []*track.ResultComment) error {
	lastComments = comments
	return nil
}

func TestReportCompletedRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		repo := "https://chromium-review.googlesource.com"
		ref := "refs/changes/88/508788/1"

		run := &track.Run{}
		err := ds.Put(ctx, run)
		So(err, ShouldBeNil)
		sr := &track.ServiceRequest{
			Parent:  ds.KeyForObj(ctx, run),
			GitRepo: repo,
			GitRef:  ref,
		}
		err = ds.Put(ctx, sr)
		So(err, ShouldBeNil)
		analyzers := []*track.AnalyzerInvocation{
			{
				Parent:            ds.KeyForObj(ctx, run),
				Name:              "Hello",
				NumResultComments: 1,
			},
			{
				Parent:            ds.KeyForObj(ctx, run),
				Name:              "Lint",
				NumResultComments: 2,
			},
		}
		err = ds.Put(ctx, analyzers)
		So(err, ShouldBeNil)

		Convey("Report completed request", func() {
			err := reportCompleted(ctx, &admin.ReportCompletedRequest{
				RunId: run.ID,
			}, mockGerritAPI{})
			So(err, ShouldBeNil)
			So(lastMsg, ShouldContainSubstring, "3 results")
		})
	})
}
