// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package args contains the logic for assembling all data required for
// creating an individual task request.
package args

import (
	"context"
	"infra/libs/skylab/request"
	"reflect"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

// RetryModifier defines the inputs for modifying a retry attempt's arguments.
type RetryModifier struct {
	// RetryNumber represents how many retries this build has performed.
	RetryNumber int32
	// PrevTestCaseResults represents the test case results from the build that is being retried.
	PrevTestCaseResults []*steps.ExecuteResponse_TaskResult_TestCaseResult
}

// ModifyArgs injects the Retry modifications into the arguments
func (rm *RetryModifier) ModifyArgs(ctx context.Context, args request.Args) error {
	if args.TestRunnerRequest != nil && !reflect.DeepEqual(*args.TestRunnerRequest, skylab_test_runner.Request{}) {
		args.TestRunnerRequest.RetryNumber = rm.RetryNumber
		return nil
	} else if !args.CFTIsEnabled || args.CFTTestRunnerRequest == nil || reflect.DeepEqual(*args.CFTTestRunnerRequest, skylab_test_runner.CFTTestRequest{}) {
		return nil
	}
	args.CFTTestRunnerRequest.RetryNumber = rm.RetryNumber

	testSuites := []*testapi.TestSuite{}
	for _, testSuite := range args.CFTTestRunnerRequest.TestSuites {
		testCases := testSuite.GetTestCaseIds().TestCaseIds
		if len(testCases) <= 1 {
			testSuites = append(testSuites, testSuite)
			continue
		}
		testSuites = append(testSuites, &api.TestSuite{
			Name: testSuite.Name,
			Spec: &testapi.TestSuite_TestCaseIds{
				TestCaseIds: &testapi.TestCaseIdList{
					TestCaseIds: filterTestsWithoutVerdictPassed(testCases, rm.PrevTestCaseResults),
				},
			},
		})
	}
	args.CFTTestRunnerRequest.TestSuites = testSuites

	return nil
}

// filterTestsWithoutVerdictPassed removes any test case that exists inside the previous test case
// results and contains a verdict of passed.
func filterTestsWithoutVerdictPassed(
	testCases []*testapi.TestCase_Id,
	prevTestCaseResults []*steps.ExecuteResponse_TaskResult_TestCaseResult,
) []*testapi.TestCase_Id {
	testCaseResultsMap := make(map[string]test_platform.TaskState_Verdict)
	for _, prevTestCaseResult := range prevTestCaseResults {
		testCaseResultsMap[prevTestCaseResult.Name] = prevTestCaseResult.Verdict
	}
	testCaseIds := []*testapi.TestCase_Id{}
	for _, testCase := range testCases {
		if verdict, exists := testCaseResultsMap[testCase.Value]; exists && verdict == test_platform.TaskState_VERDICT_PASSED {
			continue
		}
		testCaseIds = append(testCaseIds, testCase)
	}
	return testCaseIds
}
