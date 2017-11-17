// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
	trit "infra/tricium/appengine/common/testing"
)

const (
	commentID = "1234556"
)

func TestReport(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		/*
			Convey("Report not useful request", func() {
				_, _, err := report(ctx, commentID, "")
				So(err, ShouldBeNil)
			})
		*/

		Convey("Validates valid request", func() {
			err := validateReportRequest(ctx, &tricium.ReportNotUsefulRequest{
				CommentId:   commentID,
				MoreDetails: "Some more info",
			})
			So(err, ShouldBeNil)
		})

		Convey("Fails invalid request", func() {
			err := validateReportRequest(ctx, &tricium.ReportNotUsefulRequest{
				MoreDetails: "More info", // missing comment ID
			})
			So(err, ShouldNotBeNil)
		})
	})
}
