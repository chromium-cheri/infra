// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package backfill

import (
	"github.com/golang/protobuf/proto"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
)

// TODO: Should return (nil, nil) if the computed test plan is empty.
func Compute(r *steps.ComputeBackfillRequest) (*steps.ComputeBackfillResponse, error) {
	tp, err := computePlan(r.GetEnumeration(), r.GetExecution())
	if err != nil {
		return nil, err
	}
	br := proto.Clone(r.GetRequest()).(*test_platform.Request)
	br.TestPlan = tp
	return &steps.ComputeBackfillResponse{
		Request: br,
	}, nil
}

func computePlan(enumeration *steps.EnumerationResponse, execution *steps.ExecuteResponse) (*test_platform.Request_TestPlan, error) {
	return nil, nil
}
