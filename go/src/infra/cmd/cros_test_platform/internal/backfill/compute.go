// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backfill

import (
	"github.com/golang/protobuf/proto"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

// Compute computes the backfill response for a single request and execution.
func Compute(r *steps.ComputeBackfillRequest) (*steps.ComputeBackfillResponse, error) {
	tp, err := computePlan(r.GetEnumeration(), r.GetExecution())
	if err != nil {
		return nil, err
	}
	if tp == nil {
		return &steps.ComputeBackfillResponse{}, nil
	}

	br := proto.Clone(r.GetRequest()).(*test_platform.Request)
	br.TestPlan = tp
	return &steps.ComputeBackfillResponse{
		Request: br,
	}, nil
}

func computePlan(enumeration *steps.EnumerationResponse, execution *steps.ExecuteResponse) (*test_platform.Request_TestPlan, error) {
	ret := &test_platform.Request_TestPlan{
		Enumeration: &test_platform.Request_Enumeration{},
	}
	for i := range enumeration.GetAutotestInvocations() {
		if needsBackfill(execution.ConsolidatedResults[i]) {
			ret.Enumeration.AutotestInvocations = append(ret.Enumeration.AutotestInvocations, &test_platform.Request_Enumeration_AutotestInvocation{
				DisplayName: enumeration.AutotestInvocations[i].DisplayName,
			})
		}
	}

	if len(ret.Enumeration.AutotestInvocations) == 0 {
		return nil, nil
	}
	return ret, nil
}

func needsBackfill(r *steps.ExecuteResponse_ConsolidatedResult) bool {
	s := r.Attempts[0].State
	return !(s.LifeCycle == test_platform.TaskState_LIFE_CYCLE_COMPLETED &&
		s.Verdict == test_platform.TaskState_VERDICT_PASSED)
}
