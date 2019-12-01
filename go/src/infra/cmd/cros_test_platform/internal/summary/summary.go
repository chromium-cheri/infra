// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package summary

import (
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

// For computes the summary for the given execution response.
func For(r *steps.SummarizeRequests) (*steps.SummarizeResponse, error) {
	s := &steps.RecipeStep{}
	if containsNoResult(r) {
		s.Status = steps.RecipeStep_StatusFailure
		addText(s, "Result contains no test cases.")
	} else {

		s.Status = steps.RecipeStep_StatusSuccess
		s.SubSteps = []*steps.RecipeStep{
			{
				Name:   "obviously wrong name",
				Status: steps.RecipeStep_StatusSuccess,
				SubSteps: []*steps.RecipeStep{
					{
						Name:   "passed",
						Status: steps.RecipeStep_StatusSuccess,
					},
				},
			},
		}
	}

	return &steps.SummarizeResponse{
		Step: s,
	}, nil
}

func containsNoResult(r *steps.SummarizeRequests) bool {
	return !containsSomeResult(r)
}

func containsSomeResult(r *steps.SummarizeRequests) bool {
	for _, sr := range r.GetTaggedRequests() {
		for _, cs := range sr.GetExecution().GetConsolidatedResults() {
			for _, a := range cs.GetAttempts() {
				if a.GetName() != "" {
					return true
				}
			}
		}
	}
	return false
}
func addText(r *steps.RecipeStep, t string) {
	r.Texts = append(r.Texts, t)
}
