// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package summary

import (
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

func TestNoResults(t *testing.T) {
	var cases = []struct {
		Tag      string
		Requests *steps.SummarizeRequests
	}{
		{
			Tag:      "nil responses",
			Requests: &steps.SummarizeRequests{},
		},
		{
			Tag: "no results",
			Requests: &steps.SummarizeRequests{
				TaggedRequests: map[string]*steps.SummarizeRequest{
					"default": {},
				},
			},
		},
		{
			Tag: "no attempts",
			Requests: &steps.SummarizeRequests{
				TaggedRequests: map[string]*steps.SummarizeRequest{
					"default": {
						Execution: &steps.ExecuteResponse{
							ConsolidatedResults: []*steps.ExecuteResponse_ConsolidatedResult{},
						},
					},
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			got, err := For(c.Requests)
			if err != nil {
				t.Fatalf("error: %s", err)
			}
			assertOverallStatus(t, got, steps.RecipeStep_StatusFailure)
		})
	}
}

func assertOverallStatus(t *testing.T, got *steps.SummarizeResponse, want steps.RecipeStep_Status) {
	assertStepStatus(t, got.GetStep(), want)
}

func assertStepStatus(t *testing.T, got *steps.RecipeStep, want steps.RecipeStep_Status) {
	s := got.GetStatus()
	if s != want {
		t.Errorf("Incorrect overall status, want %s, got %s", want.String(), s.String())
	}
}

// TODO(pprabhu) Decide what to do about PASSED_ON_RETRY
func TestSuccessfullResult(t *testing.T) {
	got, err := For(singleTaskRequest(&steps.ExecuteResponse_TaskResult{
		Name: "some_task",
		State: &test_platform.TaskState{
			LifeCycle: test_platform.TaskState_LIFE_CYCLE_COMPLETED,
			Verdict:   test_platform.TaskState_VERDICT_PASSED,
		},
		TaskUrl: "https://chromeos-swarming.appspot.com/task?id=48c913e9b603ff10",
		LogUrl:  "https://stainless.corp.google.com/browse/chromeos-autotest-results/swarming-48c87fbd6263bf10/1/",
	}))
	if err != nil {
		t.Fatalf("error: %s", err)
	}
	assertOverallStatus(t, got, steps.RecipeStep_StatusSuccess)
	assertSingleSubStepWithStatus(t, got, steps.RecipeStep_StatusSuccess)
	// Also check TaskUrl and LogUrl
	s := got.Step.SubSteps[0]
	_ = s
}

func assertSingleSubStepWithStatus(t *testing.T, got *steps.SummarizeResponse, want steps.RecipeStep_Status) {
	ss := got.GetStep().GetSubSteps()
	if len(ss) != 1 {
		t.Errorf("want 1 substep, found %d", len(ss))
		return
	}
	assertStepStatus(t, ss[0], want)
}

func singleTaskRequest(attempts ...*steps.ExecuteResponse_TaskResult) *steps.SummarizeRequests {
	return &steps.SummarizeRequests{
		TaggedRequests: map[string]*steps.SummarizeRequest{
			"default": {
				Execution: &steps.ExecuteResponse{
					ConsolidatedResults: []*steps.ExecuteResponse_ConsolidatedResult{
						{Attempts: attempts},
					},
				},
			},
		},
	}
}
