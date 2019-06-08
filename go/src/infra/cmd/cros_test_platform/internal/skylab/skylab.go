// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package skylab implements helpers used by the skylab-backend subcommand.
package skylab

import (
	"context"

	"github.com/google/uuid"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform/environment"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/steps"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"

	"infra/libs/skylab/request"
	"infra/libs/skylab/worker"
)

// Tasker defines an interface for creating swarming tasks. It is implemented
// by swarming_tasker.Client, but is also suitable for a fake implementation
// for testing purposes.
type Tasker interface {
	CreateTask(context.Context, *swarming.SwarmingRpcsNewTaskRequest) (*swarming.SwarmingRpcsTaskRequestMetadata, error)
}

// wrappedEnv implements worker.Environment
type wrappedEnv struct {
	environment.SkylabWorker
}

func (w wrappedEnv) GenerateLogPrefix() string {
	return "skylab/" + uuid.New().String()
}

func (w wrappedEnv) LUCIProject() string {
	return w.LuciProject
}

func (w wrappedEnv) LogDogHost() string {
	return w.SkylabWorker.LogDogHost
}

// RunningTest represents all the attempts to run a particular enumerated
// test against a skylab backend.
type RunningTest struct {
	test *steps.EnumerationResponse_Test

	AttemptRequestIDs []string
	Completed         bool
}

// NewTest creates a new RunningTest.
func NewTest(t *steps.EnumerationResponse_Test) *RunningTest {
	return &RunningTest{test: t}
}

func (r *RunningTest) toRequest(e environment.SkylabWorker) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	cmd := worker.Command{
		// TODO(akeshet): Populate this based on the details of test.
	}
	cmd.Config(wrappedEnv{e})

	// TODO(akeshet): Determine these parameters based on enumerated test and
	// global parameters.
	var tags []string
	var provisionableDimensions []string
	var dimensions []string
	var timeoutMin int
	var priority int64
	var parent string

	return request.New(cmd, tags, provisionableDimensions, dimensions, timeoutMin, priority, parent)
}

// CreateTask creates a task for the given test.
func (r *RunningTest) CreateTask(ctx context.Context, t Tasker, env environment.SkylabWorker) error {
	req, err := r.toRequest(env)
	if err != nil {
		return err
	}

	resp, err := t.CreateTask(ctx, req)
	if err != nil {
		return err
	}

	r.AttemptRequestIDs = append(r.AttemptRequestIDs, resp.TaskId)

	return nil
}
