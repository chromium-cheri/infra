// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPylintParsingFunctions(t *testing.T) {
	Convey("analyzeFiles", t, func() {
		Convey("Looking for a word in a line returns the appropriate range of characters", func() {
			start, end := findWordInLine("test", "this is a test of a function")
			So(start, ShouldEqual, 10)
			So(end, ShouldEqual, 14)
		})

		Convey("The appropriate comment formats are determined from the file extensions", func() {
			pythonFormat := getLangCommentPattern(".py")
			So(pythonFormat, ShouldResemble, &commentFormats{
				singleLine:     "#",
				multilineStart: `"""`,
				multilineEnd:   `"""`,
			})

			cFormat := getLangCommentPattern(".c")
			So(cFormat, ShouldResemble, &commentFormats{
				singleLine:     "//",
				multilineStart: `/*`,
				multilineEnd:   `*/`,
			})

			htmlFormat := getLangCommentPattern(".html")
			So(htmlFormat, ShouldResemble, &commentFormats{
				multilineStart: `<!--`,
				multilineEnd:   `-->`,
			})
		})

		//Convey("Analyzing normal C file generates the appropriate comments", func() {
		//	fileContent := "this is an //aberation\n" +
		//		"not a comment so iminent shouldn't be flagged\n" +
		//		"//wanna has a reason to be disabled\n" +
		//		"/*a\ncombinatins of\nlines\n" +
		//		"ignore GAE*/\n"
		//
		//	expected := &tricium.Data_Results{
		//		Comments: []*tricium.Data_Comment{
		//			{
		//				Path:      "test.txt",
		//				Message:   `"aberation" is a possible misspelling of: aberration`,
		//				Category:  "SpellChecker",
		//				StartLine: 1,
		//				EndLine:   1,
		//				StartChar: 0,
		//				EndChar:   9,
		//				Suggestions: []*tricium.Data_Suggestion{
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "aberration",
		//								StartLine:   1,
		//								EndLine:     1,
		//								StartChar:   0,
		//								EndChar:     10,
		//							},
		//						},
		//					},
		//				},
		//			},
		//			{
		//				Path:      "test.txt",
		//				Message:   `"iminent" is a possible misspelling of: eminent, imminent, immanent`,
		//				Category:  "SpellChecker",
		//				StartLine: 2,
		//				EndLine:   2,
		//				StartChar: 0,
		//				EndChar:   7,
		//				Suggestions: []*tricium.Data_Suggestion{
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "eminent",
		//								StartLine:   2,
		//								EndLine:     2,
		//								StartChar:   0,
		//								EndChar:     7,
		//							},
		//						},
		//					},
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "imminent",
		//								StartLine:   2,
		//								EndLine:     2,
		//								StartChar:   0,
		//								EndChar:     8,
		//							},
		//						},
		//					},
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "immanent",
		//								StartLine:   2,
		//								EndLine:     2,
		//								StartChar:   0,
		//								EndChar:     8,
		//							},
		//						},
		//					},
		//				},
		//			},
		//			{
		//				Path:      "test.txt",
		//				Message:   `"iminent" is a possible misspelling of: eminent, imminent, immanent`,
		//				Category:  "SpellChecker",
		//				StartLine: 5,
		//				EndLine:   5,
		//				StartChar: 0,
		//				EndChar:   7,
		//				Suggestions: []*tricium.Data_Suggestion{
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "eminent",
		//								StartLine:   5,
		//								EndLine:     5,
		//								StartChar:   0,
		//								EndChar:     7,
		//							},
		//						},
		//					},
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "imminent",
		//								StartLine:   5,
		//								EndLine:     5,
		//								StartChar:   0,
		//								EndChar:     8,
		//							},
		//						},
		//					},
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "immanent",
		//								StartLine:   5,
		//								EndLine:     5,
		//								StartChar:   0,
		//								EndChar:     8,
		//							},
		//						},
		//					},
		//				},
		//			},
		//			{
		//				Path:      "test.txt",
		//				Message:   `"combinatins" is a possible misspelling of: combinations`,
		//				Category:  "SpellChecker",
		//				StartLine: 5,
		//				EndLine:   5,
		//				StartChar: 21,
		//				EndChar:   32,
		//				Suggestions: []*tricium.Data_Suggestion{
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "combinations",
		//								StartLine:   5,
		//								EndLine:     5,
		//								StartChar:   21,
		//								EndChar:     33,
		//							},
		//						},
		//					},
		//				},
		//			},
		//			{
		//				Path:      "test.txt",
		//				Message:   `"Carnigie-Mellon" is a possible misspelling of: Carnegie-Mellon`,
		//				Category:  "SpellChecker",
		//				StartLine: 8,
		//				EndLine:   8,
		//				StartChar: 0,
		//				EndChar:   15,
		//				Suggestions: []*tricium.Data_Suggestion{
		//					{
		//						Description: "Misspelling fix suggestion",
		//						Replacements: []*tricium.Data_Replacement{
		//							{
		//								Path:        "test.txt",
		//								Replacement: "Carnegie-Mellon",
		//								StartLine:   8,
		//								EndLine:     8,
		//								StartChar:   0,
		//								EndChar:     15,
		//							},
		//						},
		//					},
		//				},
		//			},
		//		},
		//	}
		//
		//	comments := analyzeFile("test.c", buildDict("dictionary.txt"))
		//	So(comments, ShouldResemble, expected)
		//})
	})
}
