// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCheckMissingCopyright(t *testing.T) {
	Convey("Test Environment", t, func() {
		Convey("Correct copyright", func() {
			path := "test/src/good.cpp"
			So(checkCopyright(path), ShouldBeNil)
		})
		Convey("Incorrect copyright", func() {
			path := "test/src/bad.cpp"
			c := checkCopyright(path)
			So(c, ShouldNotBeNil)
			So(c.Message, ShouldEqual, "Incorrect copyright statement")
			So(c.StartLine, ShouldEqual, 0)
			So(c.EndLine, ShouldEqual, 0)
			So(c.StartChar, ShouldEqual, 0)
			So(c.EndChar, ShouldEqual, 0)
		})
		Convey("Missing copyright", func() {
			path := "test/src/missing.cpp"
			c := checkCopyright(path)
			So(c, ShouldNotBeNil)
			So(c.Message, ShouldEqual, "Missing copyright statement")
			So(c.StartLine, ShouldEqual, 0)
			So(c.EndLine, ShouldEqual, 0)
			So(c.StartChar, ShouldEqual, 0)
			So(c.EndChar, ShouldEqual, 0)
		})
	})
}
