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

		run := &track.Run{}
		err := ds.Put(ctx, run)
		So(err, ShouldBeNil)
		runKey := ds.KeyForObj(ctx, run)
		sr := &track.ServiceRequest{
			Parent:  runKey,
			GitRepo: repo,
			GitRef:  ref,
		}
		err = ds.Put(ctx, sr)
		So(err, ShouldBeNil)
		analyzerKey := ds.NewKey(ctx, "AnalyzerInvocation", analyzerName, 0, runKey)
		analyzer := &track.AnalyzerInvocation{
			ID:                analyzerKey.String(),
			Parent:            analyzerKey.Parent(),
			Name:              analyzerName,
			NumResultComments: 2,
		}
		err = ds.Put(ctx, analyzer)
		So(err, ShouldBeNil)
		worker := &track.WorkerInvocation{
			ID:     analyzerName + "_Ubuntu",
			Parent: analyzerKey,
		}
		err = ds.Put(ctx, worker)
		So(err, ShouldBeNil)
		workerKey := ds.KeyForObj(ctx, worker)
		results := []*track.ResultComment{
			{
				Parent:  workerKey,
				Comment: "Line too long",
			},
			{
				Parent:  workerKey,
				Comment: "Line too short",
			},
		}
		err = ds.Put(ctx, results)
		So(err, ShouldBeNil)

		Convey("Report results request", func() {
			err := reportResults(ctx, &admin.ReportResultsRequest{
				RunId:    run.ID,
				Analyzer: analyzerName,
			}, mockGerritAPI{})
			So(err, ShouldBeNil)
			So(len(lastComments), ShouldEqual, len(results))
		})
	})
}
