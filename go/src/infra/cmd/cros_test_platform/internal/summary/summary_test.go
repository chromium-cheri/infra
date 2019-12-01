// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package summary

import (
	"strings"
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
			expectOverallStatus(t, got, steps.RecipeStep_StatusFailure)
		})
	}
}

func expectOverallStatus(t *testing.T, got *steps.SummarizeResponse, want steps.RecipeStep_Status) {
	t.Helper()
	expectStepStatus(t, got.GetStep(), want)
}

func expectStepStatus(t *testing.T, s *steps.RecipeStep, want steps.RecipeStep_Status) {
	t.Helper()
	if s.GetStatus() != want {
		t.Errorf("Incorrect status, want %s got %s", want.String(), s.GetStatus().String())
	}
}

// TODO(pprabhu) Decide what to do about PASSED_ON_RETRY
// TODO(pprabhu) Add separate test for TaskUrl and LogUrl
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
	expectOverallStatus(t, got, steps.RecipeStep_StatusSuccess)
	resp := assertAndExtractSingleResponse(t, got)
	expectStepStatus(t, resp, steps.RecipeStep_StatusSuccess)
	expectStepStatus(t, assertAndExtractPassingSubStep(t, resp), steps.RecipeStep_StatusSuccess)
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

func assertAndExtractPassingSubStep(t *testing.T, s *steps.RecipeStep) *steps.RecipeStep {
	t.Helper()
	return extractSubStepWithNameContains(t, s, "passed")
}

func extractSubStepWithNameContains(t *testing.T, s *steps.RecipeStep, text string) *steps.RecipeStep {
	t.Helper()
	got := []*steps.RecipeStep{}
	for _, ss := range s.GetSubSteps() {
		if strings.Contains(ss.Name, text) {
			got = append(got, ss)
		}
	}
	switch len(got) {
	case 0:
		t.Fatalf("no step wiht name containing text |%s|", text)
	case 1:
		return got[0]
	default:
		t.Fatalf("%d steps with name containing text |%s|, want 1", len(got), text)
	}
	return nil
}

func assertAndExtractSingleResponse(t *testing.T, got *steps.SummarizeResponse) *steps.RecipeStep {
	t.Helper()
	ss := got.GetStep().GetSubSteps()
	if len(ss) != 1 {
		t.Fatalf("want 1 substep, found %d", len(ss))
		return nil
	}
	return ss[0]
}
