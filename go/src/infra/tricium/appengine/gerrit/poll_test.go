// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package gerrit

import (
	"fmt"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

// TODO(emso): mock rest API
// TODO(emso): mock config provider

func TestPoll(t *testing.T) {
	Convey("Test Environment", t, func() {
		tt := &trit.Testing{}
		ctx := tt.Context()

		// No changes in mock

		Convey("First Poll creates tracking entries", func() {
			err := poll(ctx, &mockRestAPI{})
			So(err, ShouldBeNil)

		})

		Convey("No changes cause no Analyze request", func() {
			err := poll(ctx, &mockRestAPI{})
			So(err, ShouldBeNil)

		})

		// Fill up with some changes

		Convey("Change results in Analyze request", func() {
			err := poll(ctx, &mockRestAPI{})
			So(err, ShouldBeNil)
		})

		Convey("Second poll uses timestamp of most recent change", func() {
			err := poll(ctx, &mockRestAPI{})
			So(err, ShouldBeNil)
		})

		// Fill up with changes causing a page

		Convey("Poller handles pages of results", func() {
			err := poll(ctx, &mockRestAPI{})
			So(err, ShouldBeNil)
			// multiple pages are handled with out errors
		})

	})
}
