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

func TestParamsFallthrough(t *testing.T) {
	model := "some-model"
	r := &test_platform.Request{
		Params: &test_platform.Request_Params{
			HardwareAttributes: &test_platform.Request_Params_HardwareAttributes{
				Model: model,
			},
		},
	}
	br, err := Compute(&steps.ComputeBackfillRequest{Request: r})
	if err != nil {
		t.Fatalf("Error in Compute(%s): %s", r, err)
	}
	if got := br.GetRequest().GetParams().GetHardwareAttributes().GetModel(); got != model {
		t.Errorf("Incorrect model in backfill request, want %s, got %s", model, got)
	}

	r.Params.HardwareAttributes.Model = "some-other-model"
	if got := br.GetRequest().GetParams().GetHardwareAttributes().GetModel(); got != model {
		t.Errorf("Backfill request did not clone params")
	}
}

func TestPlanComputationForFailedRun(t *testing.T) {
	cases := []struct {
		Tag         string
		Enumeration *steps.EnumerationResponse
		Execution   *steps.ExecuteResponse
		Want        *test_platform.Request_TestPlan
	}{
		{
			Tag: "no enumeration or execution",
		},
		{
			Tag:         "one enumeration with failed execution",
			Enumeration: enumerationsWithDisplayNames("some_test"),
			Execution:   executeResponse(consolidated(attempt(test_platform.TaskState_LIFE_CYCLE_COMPLETED, test_platform.TaskState_VERDICT_FAILED))),
			// Should be non-empty.
		},
		// one enumeration, complete, success => nil return
		// one enumeration, complete, no verdict => include
		// one enumeration, in-flight, success => include
		// one enumeration, multiple attempts all fail => include
		// one enumeration , multiple attempts, last pass => nil return
		// two enumerations, (complete, failed), (complete, success) => include first only
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			br, err := Compute(&steps.ComputeBackfillRequest{
				Request:     &test_platform.Request{},
				Enumeration: c.Enumeration,
				Execution:   c.Execution,
			})
			if err != nil {
				t.Fatalf("Error in Compute(): %s", err)
			}
			if diff := pretty.Compare(c.Want, br.GetRequest().GetTestPlan()); diff != "" {
				t.Errorf("Incorrect test plan, -want +got: %s", diff)
			}
		})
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

func executeResponse(consolidatedResults ...*steps.ExecuteResponse_ConsolidatedResult) *steps.ExecuteResponse {
	return &steps.ExecuteResponse{
		ConsolidatedResults: consolidatedResults,
	}
}

func consolidated(attempts ...*steps.ExecuteResponse_TaskResult) *steps.ExecuteResponse_ConsolidatedResult {
	return &steps.ExecuteResponse_ConsolidatedResult{
		Attempts: attempts,
	}
}

func attempt(ls test_platform.TaskState_LifeCycle, v test_platform.TaskState_Verdict) *steps.ExecuteResponse_TaskResult {
	return &steps.ExecuteResponse_TaskResult{
		State: &test_platform.TaskState{
			LifeCycle: ls,
			Verdict:   v,
		},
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
