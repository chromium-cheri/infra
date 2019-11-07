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
	if enumeration == nil {
		return nil, nil
	}

	return testPlanForEnumeration(enumeration), nil
}

func testPlanForEnumeration(e *steps.EnumerationResponse) *test_platform.Request_TestPlan {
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
