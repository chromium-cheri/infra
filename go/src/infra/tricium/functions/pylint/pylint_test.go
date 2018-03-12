// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"infra/tricium/api/v1"
)

func TestPylintParsingFunctions(t *testing.T) {

	Convey("scanPylintOutput", t, func() {

		Convey("Parsing empty buffer gives no warnings", func() {
			buf := strings.NewReader("")
			s := bufio.NewScanner(buf)
			So(s, ShouldNotBeNil)
			// TODO: finish this test
		})
		// TODO: fuller example pylint output
	})

	Convey("parsePylintLine", t, func() {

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
