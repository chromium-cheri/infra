// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/tricium/api/v1"
)

func TestClangFormat(t *testing.T) {
	Convey("Test Environment", t, func() {
		Convey("Formatted properly", func() {
			path := "test/src/good.cpp"
			So(checkFormatting(path), ShouldBeNil)
		})
		Convey("Not formatted properly", func() {
			path := "test/src/bad.cpp"
			c := checkFormatting(path)
			So(c, ShouldResemble, &tricium.Data_Comment{
				Category: "ClangFormat/Unformatted",
				Message:  "Unformatted file. Please run:\n\nclang-format -i test/src/bad.cpp",
				Path:     path,
			})
		})
	})
}
