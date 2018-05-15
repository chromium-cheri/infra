// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"infra/tricium/api/v1"
)

// These tests read from files on the filesystem, so modifying the tests may
// require modifying the example test files.
const (
	unformmatted string = "test/src/unformatted.go"
	formatted    string = "test/src/formatted.go"
)

func TestCopyrightChecker(t *testing.T) {

	Convey("Produces no comment for formatted file", t, func() {
		So(checkFormat(formatted), ShouldBeNil)
	})

	Convey("Makes a comment for unformatted file.", t, func() {
		c := checkFormat(unformmatted)
		So(c, ShouldNotBeNil)
		So(c, ShouldResemble, &tricium.Data_Comment{
			Category: "GoFormat/Unformatted",
			Message: ("File not formatted properly.\n" +
				"Run the following to format:\n" +
				"gofmt -w test/src/unformatted.go"),
			Path:      unformmatted,
			StartLine: 0,
			EndLine:   0,
			StartChar: 0,
			EndChar:   0,
		})
	})

}
