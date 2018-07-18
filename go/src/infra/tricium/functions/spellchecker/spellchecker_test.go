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

	Convey("scanCodespellOutput", t, func() {

		Convey("Parsing empty buffer gives no warnings", func() {
			buf := strings.NewReader("")
			s := bufio.NewScanner(buf)
			So(s, ShouldNotBeNil)

			results := &tricium.Data_Results{}
			scanCodespellOutput(s, results, nil)
			So(results.Comments, ShouldBeEmpty)
		})

		Convey("Parsing normal codespell output generates the appropriate comments", func() {
			output := "test.txt:2: aberation  ==> aberration\n" +
				"test.txt:8: iminent  ==> eminent, imminent, immanent\n" +
				"test.txt:9: wanna  ==> want to  | disabled because one might want to allow informal pronunciation\n"

			expected := &tricium.Data_Results{
				Comments: []*tricium.Data_Comment{
					{
						Path:      "test.txt",
						Message:   `Misspelled word: "aberation"`,
						Category:  "Spellcheck",
						StartLine: 2,
						Suggestions: []*tricium.Data_Suggestion{
							{
								Description: "Misspelling fix suggestion",
								Replacements: []*tricium.Data_Replacement{
									{
										Path:        "test.txt",
										Replacement: "aberration",
										StartLine:   2,
									},
								},
							},
						},
					},
					{
						Path:      "test.txt",
						Message:   `Misspelled word: "iminent"`,
						Category:  "Spellcheck",
						StartLine: 8,
						Suggestions: []*tricium.Data_Suggestion{
							{
								Description: "Misspelling fix suggestion",
								Replacements: []*tricium.Data_Replacement{
									{
										Path:        "test.txt",
										Replacement: "eminent",
										StartLine:   8,
									},
								},
							},
							{
								Description: "Misspelling fix suggestion",
								Replacements: []*tricium.Data_Replacement{
									{
										Path:        "test.txt",
										Replacement: "imminent",
										StartLine:   8,
									},
								},
							},
							{
								Description: "Misspelling fix suggestion",
								Replacements: []*tricium.Data_Replacement{
									{
										Path:        "test.txt",
										Replacement: "immanent",
										StartLine:   8,
									},
								},
							},
						},
					},
					{
						Path:      "test.txt",
						Message:   `Misspelled word: "wanna"`,
						Category:  "Spellcheck",
						StartLine: 9,
						Suggestions: []*tricium.Data_Suggestion{
							{
								Description: "Misspelling fix suggestion",
								Replacements: []*tricium.Data_Replacement{
									{
										Path:        "test.txt",
										Replacement: "want to",
										StartLine:   9,
									},
								},
							},
						},
					},
				},
			}

			results := &tricium.Data_Results{}
			scanCodespellOutput(bufio.NewScanner(strings.NewReader(output)), results, nil)
			So(results, ShouldResemble, expected)
		})
	})
}
