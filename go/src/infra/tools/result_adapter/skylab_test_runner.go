// Copyright 2021 The LUCI Authors. All rights reserved.
// Use of this source code is governed under the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"strings"
	"time"

	pb "go.chromium.org/luci/resultdb/proto/v1"
	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	// Failure reason prefix for incomplete test result.
	IncompleteTestFailurePrefix = "Incomplete result caused by"
	// Failure reason prefix for initial test result.
	NotRunTestFailurePrefix = "Test is not run yet"
)

// Following CrOS test_runner's convention, test_case represents a single test
// executed in an Autotest run. Described in
// http://cs/chromeos_public/infra/proto/src/test_platform/skylab_test_runner/result.proto
// Fields not used by ResultSink Test Results are omitted.
type TestRunnerResult struct {
	Autotest TestRunnerAutotest `json:"autotest_result"`
}

type TestRunnerAutotest struct {
	TestCases []TestRunnerTestCase `json:"test_cases"`
}

type TestRunnerTestCase struct {
	Name                 string    `json:"name"`
	Verdict              string    `json:"verdict"`
	HumanReadableSummary string    `json:"human_readable_summary"`
	StartTime            time.Time `json:"start_time"`
	EndTime              time.Time `json:"end_time"`
}

// ConvertFromJSON reads the provided reader into the receiver.
//
// The receiver is cleared and its fields overwritten.
func (r *TestRunnerResult) ConvertFromJSON(reader io.Reader) error {
	*r = TestRunnerResult{}
	if err := json.NewDecoder(reader).Decode(r); err != nil {
		return err
	}
	return nil
}

// ToProtos converts test results in r to []*sinkpb.TestResult.
func (r *TestRunnerResult) ToProtos(ctx context.Context) ([]*sinkpb.TestResult, error) {
	var ret []*sinkpb.TestResult
	for _, c := range r.Autotest.TestCases {
		status := genTestCaseStatus(c)
		tr := &sinkpb.TestResult{
			TestId: c.Name,
			// Sets the ResultId the same as TestId so that a second call from
			// an invocation can update the previous test result instead of
			// inserting a new row. Test_runner build will upload an initial
			// result with unexpected SKIP first and then upload it with the
			// actual status if the test execution finishes successfully.
			ResultId: c.Name,
			// The status is expected if the test passed or was skipped expectedly.
			Expected: status == pb.TestStatus_PASS || checkExpectedSkipStatus(c),
			Status:   status,
		}
		if c.HumanReadableSummary != "" {
			// Limits the maximum size of the summary html message with an offset for the additional html tags.
			summaryHtmlFormat := "<pre>%s</pre>"
			tr.SummaryHtml = fmt.Sprintf(summaryHtmlFormat, truncateString(html.EscapeString(c.HumanReadableSummary), maxSummaryHtmlBytes-len(summaryHtmlFormat)))
			tr.FailureReason = &pb.FailureReason{
				PrimaryErrorMessage: truncateString(c.HumanReadableSummary, maxPrimaryErrorBytes),
			}
		}

		if !c.StartTime.IsZero() {
			tr.StartTime = timestamppb.New(c.StartTime)
			if !c.EndTime.IsZero() {
				tr.Duration = msToDuration(float64(c.EndTime.Sub(c.StartTime).Milliseconds()))
			}
		}

		ret = append(ret, tr)
	}
	return ret, nil
}

// Converts a TestCase Verdict into a ResultSink Status.
func genTestCaseStatus(c TestRunnerTestCase) pb.TestStatus {
	if c.Verdict == "VERDICT_PASS" {
		return pb.TestStatus_PASS
	} else if c.Verdict == "VERDICT_NO_VERDICT" {
		return pb.TestStatus_SKIP
	} else if c.Verdict == "VERDICT_ERROR" {
		return pb.TestStatus_CRASH
	} else if c.Verdict == "VERDICT_ABORT" {
		return pb.TestStatus_ABORT
	}
	return pb.TestStatus_FAIL
}

// Checks if the test was skipped expectedly. If a skip test contains failure
// reason for incomplete test run or initial test result, it's skipped
// unexpectedly. Expected skip corresponds to TEST_NA while unexpected skip
// corresponds to NOT_RUN in Stainless.
func checkExpectedSkipStatus(c TestRunnerTestCase) bool {
	status := genTestCaseStatus(c)
	failureReason := c.HumanReadableSummary
	return status == pb.TestStatus_SKIP && !strings.HasPrefix(failureReason, IncompleteTestFailurePrefix) && !strings.HasPrefix(failureReason, NotRunTestFailurePrefix)
}
