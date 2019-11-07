// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backfill

import (
	"testing"

	"github.com/kylelemons/godebug/pretty"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

func TestPlanComputationForFailedRun(t *testing.T) {
	cases := []struct {
		Tag         string
		Enumeration *steps.EnumerationResponse
		Execution   *steps.ExecuteResponse
		Want        *test_platform.Request
	}{
		{
			Tag: "no enumeration or execution",
		},
		{
			Tag:         "one enumeration with failed execution",
			Enumeration: enumerationsWithDisplayNames("some_test"),
			Execution: executeResponseWithSingleAttempt(
				test_platform.TaskState_LIFE_CYCLE_COMPLETED,
				test_platform.TaskState_VERDICT_FAILED,
			),
			Want: requestWithEnumeration(cannedParams(), enumerationsWithDisplayNames("some_test")),
		},
		{
			Tag:         "one enumeration with successful execution",
			Enumeration: enumerationsWithDisplayNames("some_test"),
			Execution: executeResponseWithSingleAttempt(
				test_platform.TaskState_LIFE_CYCLE_COMPLETED,
				test_platform.TaskState_VERDICT_PASSED,
			),
			Want: nil,
		},
		// one enumeration, complete, no verdict => include
		// one enumeration, execution has 0 attempt => include
		// one enumeration, in-flight, success => include
		// one enumeration, multiple attempts all fail => include
		// one enumeration , multiple attempts, last pass => nil return
		// two enumerations, (complete, failed), (complete, success) => include first only
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			br, err := Compute(&steps.ComputeBackfillRequest{
				Request:     &test_platform.Request{Params: cannedParams()},
				Enumeration: c.Enumeration,
				Execution:   c.Execution,
			})
			if err != nil {
				t.Fatalf("Error in Compute(): %s", err)
			}
			if diff := pretty.Compare(c.Want, br.GetRequest()); diff != "" {
				t.Errorf("Incorrect backfill request, -want +got: %s", diff)
			}
		})
	}
}

func cannedParams() *test_platform.Request_Params {
	return &test_platform.Request_Params{
		HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{
			Model: "some-model",
		},
	}
}

func enumerationsWithDisplayNames(names ...string) *steps.EnumerationResponse {
	resp := &steps.EnumerationResponse{
		AutotestInvocations: make([]*steps.EnumerationResponse_AutotestInvocation, len(names)),
	}
	for i := range names {
		resp.AutotestInvocations[i] = &steps.EnumerationResponse_AutotestInvocation{
			DisplayName: names[i],
		}
	}
	return resp
}

func executeResponseWithSingleAttempt(ls test_platform.TaskState_LifeCycle, v test_platform.TaskState_Verdict) *steps.ExecuteResponse {
	return &steps.ExecuteResponse{
		ConsolidatedResults: []*steps.ExecuteResponse_ConsolidatedResult{
			{
				Attempts: []*steps.ExecuteResponse_TaskResult{
					{
						State: &test_platform.TaskState{
							LifeCycle: ls,
							Verdict:   v,
						},
					},
				},
			},
		},
	}
}

func requestWithEnumeration(p *test_platform.Request_Params, e *steps.EnumerationResponse) *test_platform.Request {
	return &test_platform.Request{
		Params:   p,
		TestPlan: testPlan(e),
	}
}

func testPlan(e *steps.EnumerationResponse) *test_platform.Request_TestPlan {
	ret := &test_platform.Request_TestPlan{
		Enumeration: &test_platform.Request_Enumeration{
			AutotestInvocations: make([]*test_platform.Request_Enumeration_AutotestInvocation, len(e.AutotestInvocations)),
		},
	}
	for i := range e.AutotestInvocations {
		ret.Enumeration.AutotestInvocations[i] = &test_platform.Request_Enumeration_AutotestInvocation{
			DisplayName: e.AutotestInvocations[i].DisplayName,
		}
	}
	return ret
}

func TestPlanComputationForRequestResponses(t *testing.T) {
	// Test different top-level responses with fixed EnumeratedResults
}

func TestEnumerationPassthrough(t *testing.T) {
	// Test that most fields of the enumeration are passed through.
}

func TestMismatchedEnumerationAndExecutionReturnsError(t *testing.T) {
	// When lenghts of the two inputs do not match, returns error.
}
