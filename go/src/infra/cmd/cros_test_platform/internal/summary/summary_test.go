// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package summary

import (
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

func TestNoResults(t *testing.T) {
	var cases = []struct {
		Tag       string
		Responses map[string]*steps.ExecuteResponse
	}{
		{
			Tag:       "nil responses",
			Responses: nil,
		},
		{
			Tag: "no results",
			Responses: map[string]*steps.ExecuteResponse{
				"default": {},
			},
		},
		{
			Tag: "no attempts",
			Responses: map[string]*steps.ExecuteResponse{
				"default": {
					ConsolidatedResults: []*steps.ExecuteResponse_ConsolidatedResult{},
				},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			got, err := For(wrapExecutions(c.Responses))
			if err != nil {
				t.Fatalf("error: %s", err)
			}
			s := got.GetStep().GetStatus()
			if s != steps.RecipeStep_StatusFailure {
				t.Errorf("Incorrect overall status, want %s, got %s",
					steps.RecipeStep_StatusFailure.String(), s.String())
			}
		})
	}
}

func wrapExecutions(es map[string]*steps.ExecuteResponse) *steps.SummarizeRequests {
	s := &steps.SummarizeRequests{
		TaggedRequests: make(map[string]*steps.SummarizeRequest),
	}
	for t, e := range es {
		s.TaggedRequests[t] = &steps.SummarizeRequest{
			Execution: e,
		}
	}
	return s
}

/*
func TestFor(t *testing.T) {
	var cases = []struct {
		Tag        string
		Executions map[string]*steps.ExecuteResponse
		Summary    []*steps.RecipeStep
	}{
		{
			Tag:        "no execution",
			Executions: nil,
			Summary:    nil,
		},
	}

	for _, c := range cases {
		t.Run(c.Tag, func(t *testing.T) {
			got, err := For(wrapExecutions(c.Executions))
			if err != nil {
				t.Fatalf("error: %s", err)
			}
			want := &steps.SummarizeResponse{
				Steps: c.Summary,
			}
			if diff := pretty.Compare(want, got); diff != "" {
				t.Errorf("Summary differs, -want +got: %s", diff)
			}
		})
	}
}

func wrapExecutions(es map[string]*steps.ExecuteResponse) *steps.SummarizeRequests {
	s := &steps.SummarizeRequests{
		TaggedRequests: make(map[string]*steps.SummarizeRequest),
	}
	for t, e := range es {
		s.TaggedRequests[t] = &steps.SummarizeRequest{
			Execution: e,
		}
	}
	return s
}
*/
