// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"testing"

	ds "github.com/luci/gae/service/datastore"
	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/admin/v1"
	trit "infra/tricium/appengine/common/testing"
	"infra/tricium/appengine/common/track"
)

func TestReportResultsRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		repo := "https://chromium-review.googlesource.com"
		ref := "refs/changes/88/508788/1"
		analyzerName := "Lint"

		run := &track.Run{
			GitRepo: repo,
			GitRef:  ref,
		}
		So(ds.Put(ctx, run), ShouldBeNil)
		runKey := ds.KeyForObj(ctx, run)
		analyzerKey := ds.NewKey(ctx, "AnalyzerRun", analyzerName, 0, runKey)
		So(ds.Put(ctx, &track.AnalyzerRun{
			ID:     analyzerName,
			Parent: analyzerKey,
		}), ShouldBeNil)
		So(ds.Put(ctx, &track.AnalyzerResult{
			ID:          "1",
			Parent:      analyzerKey,
			Name:        analyzerName,
			NumComments: 2,
		}), ShouldBeNil)
		workerName := analyzerName + "_UBUNTU"
		So(ds.Put(ctx, &track.WorkerRun{
			ID:     workerName,
			Parent: analyzerKey,
		}), ShouldBeNil)
		workerKey := ds.NewKey(ctx, "WorkerRun", workerName, 0, analyzerKey)
		results := []*track.Comment{
			{
				Parent:  workerKey,
				Comment: "Line too long",
			},
			{
				Parent:  workerKey,
				Comment: "Line too short",
			},
		}
		So(ds.Put(ctx, results), ShouldBeNil)

		Convey("Report results request", func() {
			mock := &mockGerritAPI{}
			err := reportResults(ctx, &admin.ReportResultsRequest{
				RunId:    run.ID,
				Analyzer: analyzerName,
			}, mock)
			So(err, ShouldBeNil)
			So(len(mock.LastComments), ShouldEqual, len(results))
		})
	})
}
