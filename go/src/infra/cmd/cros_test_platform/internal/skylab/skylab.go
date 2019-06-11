// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package skylab implements logic necessary for Skylab execution of an
// ExecuteRequest.
package skylab

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"

	"infra/libs/skylab/request"
)

// Run encapsulates the running state of an ExecuteRequest.
type Run struct {
	testRuns []*testRun
}

type testRun struct {
	test     *steps.EnumerationResponse_Test
	attempts []attempt
}

type attempt struct {
	taskID    string
	completed bool
	// TODO(akeshet): Add status field for completed attempt.
}

// Swarming defines an interface used to interact with a swarming service.
// It is implemented by infra/libs/skylab/swarming.Client
type Swarming interface {
	CreateTask(context.Context, *swarming_api.SwarmingRpcsNewTaskRequest) (*swarming_api.SwarmingRpcsTaskRequestMetadata, error)
	GetResults(ctx context.Context, IDs []string) ([]*swarming_api.SwarmingRpcsTaskResult, error)
}

// NewRun creates a new Run.
func NewRun(tests []*steps.EnumerationResponse_Test) *Run {
	testRuns := make([]*testRun, len(tests))
	for i, test := range tests {
		testRuns[i] = &testRun{test: test}
	}
	return &Run{testRuns}
}

// Launch TODO(akeshet): docstring.
func (r *Run) Launch(ctx context.Context, swarming Swarming) error {
	for _, testRun := range r.testRuns {
		// TODO(akeshet): Use correct args.
		req, err := request.New(request.Args{})
		if err != nil {
			return errors.Annotate(err, "launch test").Err()
		}

		resp, err := swarming.CreateTask(ctx, req)
		if err != nil {
			return errors.Annotate(err, "launch test").Err()
		}

		testRun.attempts = append(testRun.attempts, attempt{taskID: resp.TaskId})
	}
	return nil
}

// Wait TODO(akeshet): docstring.
func (r *Run) Wait(ctx context.Context, swarming Swarming) (*steps.ExecuteResponse, error) {
	for {
		complete := true
		for _, testRun := range r.testRuns {
			attempt := testRun.attempts[len(testRun.attempts)-1]
			if attempt.completed {
				continue
			}

			results, err := swarming.GetResults(ctx, []string{attempt.taskID})
			if err != nil {
				return nil, errors.Annotate(err, "wait for tests").Err()
			}

			result, err := unpackResultForAttempt(results, attempt)
			if err != nil {
				return nil, errors.Annotate(err, "wait for tests").Err()
			}

			// TODO(akeshet): Respect actual completed statuses.
			if result.State == "COMPLETED" {
				attempt.completed = true
				continue
			}

			complete = false
		}

		if complete {
			// TODO(akeshet): Construct actual response.
			return &steps.ExecuteResponse{}, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(15 * time.Second):
		}
	}
}

func unpackResultForAttempt(results []*swarming_api.SwarmingRpcsTaskResult, a attempt) (*swarming_api.SwarmingRpcsTaskResult, error) {
	if len(results) != 1 {
		return nil, fmt.Errorf("expected 1 result, got %d", len(results))
	}

	result := results[0]
	if result.TaskId != a.taskID {
		return nil, fmt.Errorf("expected result for task id %s, got %s", a.taskID, result.TaskId)
	}

	return result, nil
}
