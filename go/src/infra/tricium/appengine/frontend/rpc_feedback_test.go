// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
	trit "infra/tricium/appengine/common/testing"
)

const (
	analyzer = "Spacey"
	category = "Spacey/MixedSpace"
	stime    = "Jan 2, 2006 at 3:04pm (UTC)"
	etime    = "Jan 3, 2006 at 3:04pm (UTC)"
)

func TestFeedback(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		Convey("Feedback request", func() {
			st, _ := time.Parse(longForm, stime)
			et, _ := time.Parse(longForm, etime)
			_, _, err := feedback(ctx, analyzer, category, st, et)
			So(err, ShouldBeNil)
		})

		Convey("Validates valid request", func() {
			_, _, err := validateFeedbackRequest(ctx, &tricium.FeedbackRequest{
				Analyzer:  analyzer,
				Category:  category,
				StartTime: stime,
				EndTime:   etime,
			})
			So(err, ShouldBeNil)
		})

		Convey("Fails invalid request", func() {
			_, _, err := validateFeedbackRequest(ctx, &tricium.FeedbackRequest{
				Analyzer:  analyzer,
				Category:  category,
				StartTime: etime, // times in wrong order
				EndTime:   stime,
			})
			So(err, ShouldNotBeNil)
		})
	})
}
