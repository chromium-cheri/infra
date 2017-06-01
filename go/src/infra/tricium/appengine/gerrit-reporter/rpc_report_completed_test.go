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
var lastComments []*track.Comment

type mockGerritAPI struct {
}

func (m mockGerritAPI) PostReviewMessage(c context.Context, host, ref, msg string) error {
	lastMsg = msg
	return nil
}
func (mockGerritAPI) PostRobotComments(c context.Context, host, ref string, comments []*track.Comment) error {
	lastComments = comments
	return nil
}

func TestReportCompletedRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		repo := "https://chromium-review.googlesource.com"
		ref := "refs/changes/88/508788/1"

		run := &track.Run{
			GitRepo: repo,
			GitRef:  ref,
		}
		So(ds.Put(ctx, run), ShouldBeNil)
		runKey := ds.KeyForObj(ctx, run)
		analyzerName := "Hello"
		So(ds.Put(ctx, &track.AnalyzerRun{
			ID:     analyzerName,
			Parent: runKey,
		}), ShouldBeNil)
		analyzerKey := ds.NewKey(ctx, "AnalyzerRun", analyzerName, 0, runKey)
		So(ds.Put(ctx, &track.AnalyzerResult{
			ID:          "1",
			Parent:      analyzerKey,
			Name:        analyzerName,
			NumComments: 1,
		}), ShouldBeNil)
		analyzerName = "Lint"
		So(ds.Put(ctx, &track.AnalyzerRun{
			ID:     analyzerName,
			Parent: runKey,
		}), ShouldBeNil)
		analyzerKey = ds.NewKey(ctx, "AnalyzerRun", analyzerName, 0, runKey)
		So(ds.Put(ctx, &track.AnalyzerResult{
			ID:          "1",
			Parent:      analyzerKey,
			Name:        analyzerName,
			NumComments: 2,
		}), ShouldBeNil)

		Convey("Report completed request", func() {
			err := reportCompleted(ctx, &admin.ReportCompletedRequest{
				RunId: run.ID,
			}, mockGerritAPI{})
			So(err, ShouldBeNil)
			So(lastMsg, ShouldContainSubstring, "3 results")
		})
	})
}
