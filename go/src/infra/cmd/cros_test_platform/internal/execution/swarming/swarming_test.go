// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"context"
	"infra/libs/skylab/worker"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"

	"infra/libs/skylab/request"
)

// fakeSwarming implements skylab_api.Swarming
type fakeSwarming struct {
	botExists   bool
	createCalls []*swarming_api.SwarmingRpcsNewTaskRequest
}

func newFakeSwarming() *fakeSwarming {
	return &fakeSwarming{
		botExists: true,
	}
}

func (f *fakeSwarming) CreateTask(ctx context.Context, req *swarming_api.SwarmingRpcsNewTaskRequest) (*swarming_api.SwarmingRpcsTaskRequestMetadata, error) {
	f.createCalls = append(f.createCalls, req)
	return &swarming_api.SwarmingRpcsTaskRequestMetadata{
		TaskId: "foo-id",
	}, nil
}

func (f *fakeSwarming) GetResults(ctx context.Context, IDs []string) ([]*swarming_api.SwarmingRpcsTaskResult, error) {
	return nil, nil
}

func (f *fakeSwarming) BotExists(ctx context.Context, dims []*swarming_api.SwarmingRpcsStringPair) (bool, error) {
	return f.botExists, nil
}

func (f *fakeSwarming) setCannedBotExistsResponse(b bool) {
	f.botExists = b
}

func (f *fakeSwarming) GetTaskURL(taskID string) string {
	return ""
}

func (f *fakeSwarming) GetTaskOutputs(ctx context.Context, IDs []string) ([]*swarming_api.SwarmingRpcsTaskOutput, error) {
	return nil, nil
}

func TestNonExistentBot(t *testing.T) {
	Convey("When arguments ask for a non-existent bot", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		swarming.setCannedBotExistsResponse(false)
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
		}
		Convey("the validation fails.", func() {
			exists, err := skylab.ValidateArgs(ctx, &request.Args{})
			So(err, ShouldBeNil)
			So(exists, ShouldBeFalse)
		})
	})
}

func TestLaunchAndFetch(t *testing.T) {
	Convey("When a task is launched", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
		}
		task, err := skylab.LaunchTask(ctx, &request.Args{
			Cmd: worker.Command{
				TaskName: "foo-name",
			},
		})
		So(err, ShouldBeNil)
		Convey("the Swarming client is called with the correct args", func() {
			So(task, ShouldNotBeNil)
			So(swarming.createCalls, ShouldHaveLength, 1)
			So(swarming.createCalls[0].Name, ShouldEqual, "foo-name")
		})
	})
}

func TestTaskStates(t *testing.T) {
	Convey("When a single task", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
		}
		task, err := skylab.LaunchTask(ctx, &request.Args{
			Cmd: worker.Command{
				TaskName: "foo-name",
			},
		})
		So(err, ShouldBeNil)
		Convey("the Swarming client is called with the correct args", func() {
			So(task, ShouldNotBeNil)
			So(swarming.createCalls, ShouldHaveLength, 1)
			So(swarming.createCalls[0].Name, ShouldEqual, "foo-name")
		})
	})
}
