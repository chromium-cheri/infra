// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"path"
	"strconv"
	"strings"
	"syscall"

	"github.com/golang/protobuf/jsonpb"
	"github.com/maruel/subcommands"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
)

const (
	resultsSummaryFile = "status.log"
	exitStatusFile     = ".autoserv_execute"

	verdictStringPrefix = "END "
	undefinedName       = "----"
	serverJobName       = "SERVER_JOB"
)

// Parse subcommand: Extract test case results from status.log.
var Parse = &subcommands.Command{
	UsageLine: "parse DIR",
	ShortDesc: "Extract test case results from an autotest results directory.",
	LongDesc: `Extract test case results from an autotest results directory.

Parse the test result summary file (status.log) and the exit code file
(.autoserv_execute) created by the autotest harness inside DIR. The parsing is
a simplified version of the one done by tko/parse.

Write the parsed test case results as a JSON-pb
test_platform/skylab_test_runner/result.proto to stdout.`,
	CommandRun: func() subcommands.CommandRun {
		c := &parseRun{}
		return c
	},
}

type parseRun struct {
	subcommands.CommandRunBase
}

func (c *parseRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s\n", err)
		return 1
	}
	return 0
}

func (c *parseRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	dir := c.Flags.Args()[0]

	testCases := getTestCases(dir)

	result := skylab_test_runner.Result{
		Harness: &skylab_test_runner.Result_AutotestResult{
			AutotestResult: &skylab_test_runner.Result_Autotest{
				TestCases: testCases,
			},
		},
	}
	return printProtoJSON(a.GetOut(), &result)
}

func (c *parseRun) validateArgs() error {
	if c.Flags.NArg() != 1 {
		return errors.New("must specify exactly 1 results directory to parse")
	}
	return nil
}

// getTestCases extracts all test case results from the status.log file inside
// the given results directory.
func getTestCases(dir string) []*skylab_test_runner.Result_Autotest_TestCase {
	resultsSummaryPath := path.Join(dir, resultsSummaryFile)
	resultsSummaryContent, err := ioutil.ReadFile(resultsSummaryPath)

	if err != nil {
		// Declare the server job failed if status.log is
		// missing/corrupted.
		serverJob := makeServerJob(false)
		return []*skylab_test_runner.Result_Autotest_TestCase{&serverJob}
	}

	testCases := parseResultsFile(string(resultsSummaryContent))

	serverJob := getServerJob(dir)

	return append(testCases, &serverJob)
}

// parseResultsFile extracts all test case results from contents of a
// status.log file.
func parseResultsFile(contents string) []*skylab_test_runner.Result_Autotest_TestCase {
	lines := strings.Split(contents, "\n")
	testCases := []*skylab_test_runner.Result_Autotest_TestCase{}

	for _, line := range lines {
		testCase := parseLine(line)
		if testCase != nil {
			testCases = append(testCases, testCase)
		}
	}
	return testCases
}

// parseLine decides whether a given line of status.log contains a test case
// verdict and if so converts it into a TestCase proto.
func parseLine(line string) *skylab_test_runner.Result_Autotest_TestCase {
	parts := strings.Split(strings.Trim(line, "\t"), "\t")
	if !strings.HasPrefix(parts[0], verdictStringPrefix) {
		return nil
	}
	if len(parts) < 3 {
		return nil
	}

	testCaseName := parts[2] // Declared test name if any.
	if testCaseName == undefinedName {
		// Use subdir name if declared name not available.
		testCaseName = parts[1]
	}
	if testCaseName == undefinedName || testCaseName == "reboot" {
		// Ignore unnamed and reboot test case substeps.
		return nil
	}

	verdict := parseVerdict(parts[0])
	testCase := skylab_test_runner.Result_Autotest_TestCase{
		Name:    testCaseName,
		Verdict: verdict,
	}
	return &testCase
}

// parseVerdict converts a verdict string from status.log (e.g. "END GOOD",
// "END FAIL" etc) into a Verdict proto.
func parseVerdict(verdict string) skylab_test_runner.Result_Autotest_TestCase_Verdict {
	// Remove "END " prefix.
	switch verdict[len(verdictStringPrefix):] {
	case "GOOD", "WARN":
		return skylab_test_runner.Result_Autotest_TestCase_VERDICT_PASS
	}
	return skylab_test_runner.Result_Autotest_TestCase_VERDICT_FAIL
}

// getServerJob parses the status code file, extracts a verdict for the server
// job and returns the server job test case.
func getServerJob(dir string) skylab_test_runner.Result_Autotest_TestCase {
	exitStatusFilePath := path.Join(dir, exitStatusFile)
	content, err := ioutil.ReadFile(exitStatusFilePath)
	// Declare failure if can't read the status code.
	if err != nil {
		return makeServerJob(false)
	}
	lines := strings.Split(string(content), "\n")
	if len(lines) < 2 {
		return makeServerJob(false)
	}
	statusCode, err := strconv.Atoi(lines[1])
	if err != nil {
		return makeServerJob(false)
	}

	status := syscall.WaitStatus(statusCode)
	if !status.Exited() {
		// Server job was aborted by a signal.
		return makeServerJob(false)
	}
	if status.ExitStatus() != 0 {
		// Server job process completed with an error.
		return makeServerJob(false)
	}
	return makeServerJob(true)
}

// makeServerJob creates a server job test case proto.
func makeServerJob(passed bool) skylab_test_runner.Result_Autotest_TestCase {
	verdict := skylab_test_runner.Result_Autotest_TestCase_VERDICT_FAIL
	if passed {
		verdict = skylab_test_runner.Result_Autotest_TestCase_VERDICT_PASS
	}
	return skylab_test_runner.Result_Autotest_TestCase{
		Name:    serverJobName,
		Verdict: verdict,
	}
}

// printProtoJSON prints the parsed test cases as a JSON-pb to stdout.
func printProtoJSON(w io.Writer, result *skylab_test_runner.Result) error {
	m := jsonpb.Marshaler{
		EnumsAsInts: false,
		Indent:      "\t",
	}
	return m.Marshal(w, result)
}
