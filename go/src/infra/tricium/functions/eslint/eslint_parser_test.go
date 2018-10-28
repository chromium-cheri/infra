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

func TestEslintParsingFunctions(t *testing.T) {

	Convey("scanEslintOutput", t, func() {

		Convey("Parsing empty buffer gives no warnings", func() {
			buf := strings.NewReader("")
			s := bufio.NewScanner(buf)
			So(s, ShouldNotBeNil)

			results := &tricium.Data_Results{}
			scanEslintOutput(s, results, nil)
			So(results.Comments, ShouldBeEmpty)
		})

		Convey("Parsing normal eslint output generates the appropriate comments", func() {
			output := "1:1 error Unexpected var, use let or const instead no-var\n" +
				"1:5 error Identifier 'func_var' is not in camel case camelcase\n" +
				"1:24 error Unexpected space before function parentheses space-before-function-paren\n" +
				"✖ 3 problems (3 errors, 0 warnings)\n"

			expected := &tricium.Data_Results{
				Comments: []*tricium.Data_Comment{
					{
						Category:  "Eslint/error/no-var",
						Message:   "Unexpected var, use let or const instead.\nTo disable, add: # // eslint-disable-line no-var",
						StartLine: 1,
						StartChar: 1,
					},
					{
						Category:  "Eslint/error/camelcase",
						Message:   "Identifier 'func_var' is not in camel case.\nTo disable, add: # // eslint-disable-line camelcase",
						StartLine: 1,
						StartChar: 5,
					},
					{
						Category:  "Eslint/error/space-before-function-paren",
						Message:   "Unexpected space before function parentheses.\nTo disable, add: # // eslint-disable-line space-before-function-paren",
						StartLine: 1,
						StartChar: 24,
					},
				},
			}

			results := &tricium.Data_Results{}
			scanEslintOutput(bufio.NewScanner(strings.NewReader(output)), results, nil)
			So(results, ShouldResemble, expected)
		})
	})

	Convey("parseEslintLine", t, func() {

		Convey("Parsing valid line gives a comment", func() {
			line := "1:5 error Identifier 'func_var' is not in camel case camelcase"
			So(parseEslintLine(line), ShouldResemble, &tricium.Data_Comment{
				Category:  "Eslint/error/camelcase",
				Message:   "Identifier 'func_var' is not in camel case.\nTo disable, add: # // eslint-disable-line camelcase",
				StartLine: 1,
				StartChar: 5,
			})
		})

		Convey("Parsing some other line gives nil", func() {
			So(parseEslintLine("*********** Module name"), ShouldBeNil)
		})
	})
}
