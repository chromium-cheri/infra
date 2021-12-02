// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bufio"
	tricium "infra/tricium/api/v1"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPylintParsingFunctions(t *testing.T) {
	Convey("scanPylintOutput", t, func() {
		Convey("Parsing empty buffer gives no warnings", func() {
			buf := strings.NewReader("")
			s := bufio.NewScanner(buf)
			So(s, ShouldNotBeNil)

			results := &tricium.Data_Results{}
			scanPylintOutput(s, results)
			So(results.Comments, ShouldBeEmpty)
		})

		Convey("Parsing normal pylint output generates the appropriate comments", func() {
			output := "test.py:6:0 [convention/empty-docstring] Empty function docstring\n" +
				"test.py:6:15 [warning/unused-argument] Unused argument 'y'\n" +
				"test.py:6:18 [warning/unused-argument] Unused argument 'z'\n" +
				"test.py:12:2 [warning/unnecessary-pass] Unnecessary pass statement\n" +
				"test.py:19:10 [warning/undefined-loop-variable] Using possibly undefined loop variable 'a'\n" +
				"test.py:18:6 [warning/unused-variable] Unused variable 'a'\n" +
				"test.py:26:0 [error/undefined-variable] Undefined variable 'main'\n"

			expected := &tricium.Data_Results{
				Comments: []*tricium.Data_Comment{
					{
						Path: "test.py",
						Message: "Empty function docstring.\n" +
							"To disable, add: # pylint: disable=empty-docstring",
						Category:  "Pylint/convention/empty-docstring",
						StartLine: 6,
						StartChar: 0,
					},
					{
						Path: "test.py",
						Message: "Unused argument 'y'.\n" +
							"To disable, add: # pylint: disable=unused-argument",
						Category:  "Pylint/warning/unused-argument",
						StartLine: 6,
						StartChar: 15,
					},
					{
						Path: "test.py",
						Message: "Unused argument 'z'.\n" +
							"To disable, add: # pylint: disable=unused-argument",
						Category:  "Pylint/warning/unused-argument",
						StartLine: 6,
						StartChar: 18,
					},
					{
						Path: "test.py",
						Message: "Unnecessary pass statement.\n" +
							"To disable, add: # pylint: disable=unnecessary-pass",
						Category:  "Pylint/warning/unnecessary-pass",
						StartLine: 12,
						StartChar: 2,
					},
					{
						Path: "test.py",
						Message: "Using possibly undefined loop variable 'a'.\n" +
							"To disable, add: # pylint: disable=undefined-loop-variable",
						Category:  "Pylint/warning/undefined-loop-variable",
						StartLine: 19,
						StartChar: 10,
					},
					{
						Path: "test.py",
						Message: "Unused variable 'a'.\n" +
							"To disable, add: # pylint: disable=unused-variable",
						Category:  "Pylint/warning/unused-variable",
						StartLine: 18,
						StartChar: 6,
					},
					{
						Path: "test.py",
						Message: "Undefined variable 'main'.\n" +
							"This check could give false positives when there are wildcard imports\n" +
							"(from module import *). It is recommended to avoid wildcard imports; see\n" +
							"https://www.python.org/dev/peps/pep-0008/#imports.\n" +
							"To disable, add: # pylint: disable=undefined-variable",
						Category:  "Pylint/error/undefined-variable",
						StartLine: 26,
						StartChar: 0,
					},
				},
			}

			results := &tricium.Data_Results{}
			scanPylintOutput(bufio.NewScanner(strings.NewReader(output)), results)
			So(results, ShouldResemble, expected)
		})
	})

	Convey("parsePylintLine", t, func() {
		Convey("Parsing valid line gives a comment", func() {
			line := "src/foo.py:45:12 [warning/unused-argument] Unused argument 'z'"
			So(parsePylintLine(line), ShouldResemble, &tricium.Data_Comment{
				Category: "Pylint/warning/unused-argument",
				Message: "Unused argument 'z'.\n" +
					"To disable, add: # pylint: disable=unused-argument",
				Path:      "src/foo.py",
				StartLine: 45,
				StartChar: 12,
			})
		})

		Convey("Unused variable gives a special-case warning", func() {
			line := "src/foo.py:45:12 [warning/undefined-variable] Undefined variable 'z'"
			So(parsePylintLine(line), ShouldResemble, &tricium.Data_Comment{
				Category: "Pylint/warning/undefined-variable",
				Message: "Undefined variable 'z'.\n" +
					"This check could give false positives when there are wildcard imports\n" +
					"(from module import *). It is recommended to avoid wildcard imports; see\n" +
					"https://www.python.org/dev/peps/pep-0008/#imports.\n" +
					"To disable, add: # pylint: disable=undefined-variable",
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

// This test is somewhat fragile because it's tightly coupled to the function
// it's testing, but that's helpful in this case because it's important that the
// code stays compatible with pylint's command line interface.
func TestPylintCommand(t *testing.T) {
	Convey("toExecCommand", t, func() {
		inputDir := "inputdir"
		pkgDir := "pkgdir"
		cmd := pylintCommand{
			pkgDir:   pkgDir,
			disable:  "check1,check2",
			enable:   "check3,check4",
			inputDir: inputDir,
			files: []*tricium.Data_File{
				{Path: "foo.py"},
				{Path: "bar.py"},
			},
		}.toExecCommand()

		So(cmd.Args, ShouldResemble, []string{
			filepath.Join(pkgDir, pylintPath),
			"--rcfile",
			filepath.Join(pkgDir, "pylintrc"),
			"--msg-template",
			msgTemplate,
			"--disable",
			"check1,check2",
			"--enable",
			"check3,check4",
			filepath.Join(inputDir, "foo.py"),
			filepath.Join(inputDir, "bar.py"),
		})

		envMap := make(map[string]string)
		for _, v := range cmd.Env {
			parts := strings.Split(v, "=")
			envMap[parts[0]] = parts[1]
		}
		So(envMap["PATH"], ShouldStartWith, filepath.Join(pkgDir, pythonBinDir)+string(os.PathListSeparator))
		So(envMap["PYTHONPATH"], ShouldEqual, pylintPackagePath)
	})
}
