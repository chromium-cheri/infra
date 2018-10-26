// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package functions

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/tricium/api/v1"
)

func TestFilteringHelperFunctions(t *testing.T) {
	Convey("Exclude binary", t, func() {
		files := []*tricium.Data_File{
			{Path: "x/y/z.png", IsBinary: true},
			{Path: "x/y/z.txt"},
		}
		So(ExcludeBinary(files), ShouldResemble, []*tricium.Data_File{
			{Path: "x/y/z.txt"},
		})
	})

	Convey("Filter with an empty list of patterns", t, func() {
		// The result is the union of all files that match any of the
		// patterns, so if no patterns are given, then the result is
		// empty.
		files := []*tricium.Data_File{
			{Path: "x/y/z.py"},
			{Path: "x/y/z.txt"},
		}
		filtered, err := FilterFiles(files)
		So(err, ShouldBeNil)
		So(filtered, ShouldBeEmpty)
	})

	Convey("Filter with one pattern", t, func() {
		// Note that the pattern only has to match the basename.
		files := []*tricium.Data_File{
			{Path: "x/y/z.py"},
			{Path: "x/y/z.txt"},
		}
		filtered, err := FilterFiles(files, "*.py")
		So(err, ShouldBeNil)
		So(filtered, ShouldResemble, []*tricium.Data_File{
			{Path: "x/y/z.py"},
		})
	})

	Convey("Filter with one invalid pattern", t, func() {
		files := []*tricium.Data_File{
			{Path: "x/y/z.py"},
			{Path: "x/y/z.txt"},
		}
		_, err := FilterFiles(files, "[-]")
		So(err, ShouldNotBeNil)
	})

	Convey("Filter with two patterns", t, func() {
		files := []*tricium.Data_File{
			{Path: "x/y/z.py"},
			{Path: "x/y/z.txt"},
		}
		filtered, err := FilterFiles(files, "*.py", "*.txt")
		So(err, ShouldBeNil)
		So(filtered, ShouldResemble, files)
	})

	Convey("Filter with two patterns that overlap", t, func() {
		files := []*tricium.Data_File{
			{Path: "x/y/z.py"},
			{Path: "x/y/z.txt"},
		}
		filtered, err := FilterFiles(files, "*", "*.txt")
		So(err, ShouldBeNil)
		So(filtered, ShouldResemble, files)
	})
}
