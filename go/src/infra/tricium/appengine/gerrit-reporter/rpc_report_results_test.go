// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerritreporter

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/admin/v1"
	"infra/tricium/appengine/common"
	trit "infra/tricium/appengine/common/testing"
)

func TestReportResultsRequest(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()
		runID := int64(123456789)
		analyzer := "Hello"

		Convey("Report results request", func() {
			err := reportResults(ctx, &admin.ReportResultsRequest{
				RunId:    runID,
				Analyzer: analyzer,
			}, common.MockGerritAPI)
			So(err, ShouldBeNil)
		})
	})
}
