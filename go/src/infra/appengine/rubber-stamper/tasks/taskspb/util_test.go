// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package taskspb

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetTaskID(t *testing.T) {
	Convey("GetChangeReviewTaskID works", t, func() {
		task := &ChangeReviewTask{
			Host:            "host",
			Number:          12345,
			CurrentRevision: "123abc",
		}

		So(GetChangeReviewTaskID(task), ShouldEqual, "change(host,12345,123abc)")
	})
}
