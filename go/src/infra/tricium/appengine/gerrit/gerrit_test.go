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

func TestComposeChangesQueryURL(t *testing.T) {
	Convey("Test Environment", t, func() {
		instance := "https://chromium.googlesource.com"
		project := "playground/gerrit-tricium"
		const form = "2006-01-02 15:04:05.000000000"
		time, err := time.Parse(form, "2016-10-01 10:00:05.640000000")
		So(err, ShouldBeNil)
		formattedTime := "2016-10-01%2010:00:05.640"

		Convey("First page of poll", func() {
			So(composeChangesQueryURL(instance, project, time, 0), ShouldEqual,
				fmt.Sprintf("%s/changes/?project:%s+after:%s&o=CURRENT_REVISION&s=0",
					instance, project, formattedTime))
		})
	})
}
