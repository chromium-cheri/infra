// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
)

func TestParsePylintOutput(t *testing.T) {
	Convey("Test Environment", t, func() {
		Convey("Parsing valid line gives a comment", func() {
			line := "src/foo.py:45:12 [warning/unused-argument] Unused argument 'z'"
			So(parsePylintLine(line), ShouldResemble, &tricium.Data_Comment{
				Category:  "Pylint/warning/unused-argument",
				Message:   "Unused argument 'z'",
				Path:      "src/foo.py",
				StartLine: 45,
				StartChar: 12,
			})
		})
		Convey("Parsing some other line gives nil", func() {
			So(parsePylintLine("*********** Module name"), ShouldBeNil)
		})
	})
}
