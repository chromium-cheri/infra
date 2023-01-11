// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package args contains the logic for assembling all data required for
// creating an individual task request.
package args

import (
	"context"
	"infra/libs/skylab/request"

	"go.chromium.org/chromiumos/config/go/test/api"
	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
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
	if args.CFTIsEnabled && args.CFTTestRunnerRequest != nil {
		testSuites := []*testapi.TestSuite{}
		for _, testSuite := range args.CFTTestRunnerRequest.TestSuites {
			testCaseResultsMap := make(map[string]test_platform.TaskState_Verdict)
			for _, testCaseResult := range rm.PrevTestCaseResults {
				testCaseResultsMap[testCaseResult.Name] = testCaseResult.Verdict
			}
			testCaseIds := []*testapi.TestCase_Id{}
			for _, testCase := range testSuite.GetTestCaseIds().TestCaseIds {
				if verdict, exists := testCaseResultsMap[testCase.Value]; exists && verdict == test_platform.TaskState_VERDICT_PASSED {
					continue
				}
				testCaseIds = append(testCaseIds, testCase)
			}
			testSuites = append(testSuites, &api.TestSuite{
				Name: testSuite.Name,
				Spec: &testapi.TestSuite_TestCaseIds{
					TestCaseIds: &testapi.TestCaseIdList{
						TestCaseIds: testCaseIds,
					},
				},
			})
		}
		args.CFTTestRunnerRequest.TestSuites = testSuites
		args.CFTTestRunnerRequest.RetryNumber = rm.RetryNumber
	} else if args.TestRunnerRequest != nil {
		args.TestRunnerRequest.RetryNumber = rm.RetryNumber
	}
	return nil
}
