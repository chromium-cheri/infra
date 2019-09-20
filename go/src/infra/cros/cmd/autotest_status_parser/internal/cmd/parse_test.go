// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !windows

package cmd

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
)

var verdict = map[bool]skylab_test_runner.Result_Autotest_TestCase_Verdict{
	true:  skylab_test_runner.Result_Autotest_TestCase_VERDICT_PASS,
	false: skylab_test_runner.Result_Autotest_TestCase_VERDICT_FAIL,
}

// parseResultsFile tests

func TestParseResultsFile(t *testing.T) {
	Convey("When a status.log with various test results is parsed, the results are correct.",
		t, func() {
			// Input format: each line consists of strings separated by tab characters,
			// the first three strings in a line represent the test status, test
			// directory and test name (see README.md for a detailed description).
			input := `
START	----	Error
	ERROR	----	----	An error occured.
	ERROR	----	----	There's more to say about the error.
END ERROR	----	----

TestNA is a failing status (crbug.com/846770).
START	----	TestNA
	TEST_NA	----	----	The DUT is missing a necessary gadget.
END TEST_NA	----	----

Report unknown status strings as failing.
START	----	WeirdStatus
	WEIRD	----	----	Comments about unrecognized status values are ignored.
END WEIRD	----	----

Ignore tests without a name and a dir.
START	----	----
	FAIL	SomeDir	SomeName	Something failed.
END FAIL	----	----

Ignore tests named reboot.
START	----	reboot
	FAIL	----	----
END FAIL	----	----

The "END ..." event defines the verdict.
START	----	Contradictory
	FAIL	----	----	This test actually succeeds.
END GOOD	----	----

START	----	NestedTest
	START	----	SubTest
		WARN	----	----	A subtest warning.
	END WARN	----	----
	FAIL	----	----	An error of the outer test.
END FAIL	----	----

Declare tests that START but don't END failed.
START	----	CrashedOuter
	START	----	CrashedInner
		WARN	----	----	Something bad is happening.
	AutoservRunError: command execution error
  stderr:
  This is ignored.`
			got := parseResultsFile(input)

			want := []*skylab_test_runner.Result_Autotest_TestCase{
				testCase("Error", false, "An error occured.\nThere's more to say about the error.\n"),
				testCase("TestNA", false, "The DUT is missing a necessary gadget.\n"),
				testCase("WeirdStatus", false, ""),
				testCase("Contradictory", true, "This test actually succeeds.\n"),
				testCase("SubTest", true, "A subtest warning.\n"),
				testCase("NestedTest", false, "An error of the outer test.\n"),
				testCase("CrashedInner", false, "Something bad is happening.\n"),
				testCase("CrashedOuter", false, ""),
			}
			So(got, ShouldResemble, want)
		})
}

func TestEmptyResultFile(t *testing.T) {
	Convey("When an empty status.log is parsed, there are no results.", t, func() {
		input := ""
		got := parseResultsFile(input)

		want := []*skylab_test_runner.Result_Autotest_TestCase(nil)
		So(got, ShouldResemble, want)
	})
}

func TestPass(t *testing.T) {
	Convey("When status.log contains a GOOD status with a test name, a passing test without a comment is returned.", t, func() {
		input := `
START	Ignored	Pass
	GOOD	Ignored	Ignored	Comments about "GOOD" tests are ignored.
END GOOD	Ignored	Ignored
`
		got := parseResultsFile(input)

		want := []*skylab_test_runner.Result_Autotest_TestCase{
			testCase("Pass", true, ""),
		}
		So(got, ShouldResemble, want)
	})
}

func TestNameless(t *testing.T) {
	Convey("When a test has no name the directory name is used instead.", t, func() {
		input := `
Fall back to dir name for nameless tests.
START	NamelessDir	----
	GOOD	----	----
END GOOD	----	----
`
		got := parseResultsFile(input)

		want := []*skylab_test_runner.Result_Autotest_TestCase{
			testCase("NamelessDir", true, ""),
		}
		So(got, ShouldResemble, want)
	})
}

func TestWarn(t *testing.T) {
	Convey("When status.log contains a WARN status, a passing test with a comment is returned and INFO comments are ignored.", t, func() {
		input := `
WARN is a passing status.
START	----	Warn	This comment is ignored.
	INFO	----	----	INFO comments are ignored.
	WARN	----	----	This comment is ignored.	This is a warning.
END WARN	----	----	This comment is also ignored.
`
		got := parseResultsFile(input)

		want := []*skylab_test_runner.Result_Autotest_TestCase{
			testCase("Warn", true, "This is a warning.\n"),
		}
		So(got, ShouldResemble, want)
	})
}

func TestFail(t *testing.T) {
	Convey("When status.log contains a FAIL status, a test failure with a comment is returned.", t, func() {
		input := `
START	----	Fail
	FAIL	----	----	Something failed.
END FAIL	----	----
`
		got := parseResultsFile(input)

		want := []*skylab_test_runner.Result_Autotest_TestCase{
			testCase("Fail", false, "Something failed.\n"),
		}
		So(got, ShouldResemble, want)
	})
}

// Exit code file tests

func TestExitedWithoutErrors(t *testing.T) {
	Convey("When exit code is zero, report no exit errors",
		t, func() {
			// Input format: three lines, each containing an integer. The integer on
			// the second line is the exit status code.
			input := "42\n0\n0"

			So(exitedWithErrors(input), ShouldResemble, false)
		})
}

func TestExitedWithErrors(t *testing.T) {
	Convey("When the server job was aborted, report exit error",
		t, func() {
			// 256 = Exited with status 1.
			input := "42\n256\n0"

			So(exitedWithErrors(input), ShouldResemble, true)
		})
}

func TestAborted(t *testing.T) {
	Convey("When the server job was aborted, report exit error",
		t, func() {
			// 9 = Killed.
			input := "42\n9\n0"

			So(exitedWithErrors(input), ShouldResemble, true)
		})
}

func TestFailedToParseExitCode(t *testing.T) {
	Convey("When the exit code is not an integer, report exit error.",
		t, func() {
			input := "42\nnot_an_integer\n0"

			So(exitedWithErrors(input), ShouldResemble, true)
		})
}

func TestMissingExitCode(t *testing.T) {
	Convey("When the exit code is missing, report exit error.",
		t, func() {
			input := "42"

			So(exitedWithErrors(input), ShouldResemble, true)
		})
}

func TestEmptyExitStatusFile(t *testing.T) {
	Convey("When the exit status file is empty, report exit error.",
		t, func() {
			input := ""

			So(exitedWithErrors(input), ShouldResemble, true)
		})
}

func testCase(name string, passed bool, summary string) *skylab_test_runner.Result_Autotest_TestCase {
	output := skylab_test_runner.Result_Autotest_TestCase{
		Name:                 name,
		Verdict:              verdict[passed],
		HumanReadableSummary: summary,
	}
	return &output
}
