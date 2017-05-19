// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"testing"

	ds "github.com/luci/gae/service/datastore"
	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	trit "infra/tricium/appengine/common/testing"
	"infra/tricium/appengine/common/track"
)

func TestReportResultsRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		repo := "https://chromium-review.googlesource.com"
		ref := "refs/changes/88/508788/1"
		analyzer := "Hello"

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

		Convey("Report results request", func() {
			err := reportResults(ctx, &admin.ReportResultsRequest{
				RunId:    run.ID,
				Analyzer: analyzer,
			}, common.MockGerritAPI)
			So(err, ShouldBeNil)
		})
	})
}
