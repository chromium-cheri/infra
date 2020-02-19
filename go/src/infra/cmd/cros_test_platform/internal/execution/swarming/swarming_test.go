// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import (
	"context"
	"fmt"
	"infra/cmd/cros_test_platform/internal/execution/isolate"
	"infra/libs/skylab/worker"
	"testing"

	"go.chromium.org/chromiumos/infra/proto/go/test_platform"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"

	"github.com/golang/protobuf/jsonpb"
	. "github.com/smartystreets/goconvey/convey"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/isolated"

	"infra/libs/skylab/request"
)

// fakeSwarming implements skylab_api.Swarming
type fakeSwarming struct {
	botExists   bool
	createCalls []*swarming_api.SwarmingRpcsNewTaskRequest
	hex         string
	taskState   string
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
	var outputsRef *swarming_api.SwarmingRpcsFilesRef
	if f.hex != "" {
		outputsRef = &swarming_api.SwarmingRpcsFilesRef{
			Isolated: f.hex,
		}
	}
	return []*swarming_api.SwarmingRpcsTaskResult{
		{
			TaskId:     "foo-id",
			State:      f.taskState,
			OutputsRef: outputsRef,
		},
	}, nil
}

func (f *fakeSwarming) BotExists(ctx context.Context, dims []*swarming_api.SwarmingRpcsStringPair) (bool, error) {
	return f.botExists, nil
}

func (f *fakeSwarming) GetTaskURL(taskID string) string {
	return ""
}

func (f *fakeSwarming) setCannedBotExistsResponse(b bool) {
	f.botExists = b
}

func (f *fakeSwarming) setTaskState(s string) {
	f.taskState = s
}

func (f *fakeSwarming) setIsolatedHex(hex string) {
	f.hex = hex
}

type getCall struct {
	hex      isolated.HexDigest
	filePath string
}

type fakeGetter struct {
	result   *skylab_test_runner.Result
	getCalls []*getCall
}

func (g *fakeGetter) GetFile(_ context.Context, hex isolated.HexDigest, filePath string) ([]byte, error) {
	g.getCalls = append(g.getCalls, &getCall{
		filePath: filePath,
		hex:      hex,
	})
	m := &jsonpb.Marshaler{}
	s, err := m.MarshalToString(g.result)
	if err != nil {
		panic(fmt.Sprintf("error when marshalling %#v: %s", g.result, err))
	}
	return []byte(s), nil
}

func newFakeGetter() *fakeGetter {
	return &fakeGetter{
		result: &skylab_test_runner.Result{},
	}
}

func fakeGetterFactory(getter isolate.Getter) isolate.GetterFactory {
	return func(_ context.Context, _ string) (isolate.Getter, error) {
		return getter, nil
	}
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

func TestLaunch(t *testing.T) {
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

func TestCompletedTask(t *testing.T) {
	Convey("When a task is launched and completes", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		getter := newFakeGetter()
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
			isolateGetter:  fakeGetterFactory(getter),
		}
		task, err := skylab.LaunchTask(ctx, &request.Args{})
		So(err, ShouldBeNil)
		swarming.setTaskState("COMPLETED")
		swarming.setIsolatedHex("foo-isolated")

		Convey("the task results are reported correctly.", func() {
			res, err := task.FetchResults(ctx)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res.LifeCycle, ShouldEqual, test_platform.TaskState_LIFE_CYCLE_COMPLETED)
			So(res.Result, ShouldNotBeNil)

			So(getter.getCalls, ShouldHaveLength, 1)
			So(getter.getCalls[0].filePath, ShouldEqual, "results.json")
			So(getter.getCalls[0].hex, ShouldEqual, "foo-isolated")
		})
	})
}

func TestUnfinishedTask(t *testing.T) {
	Convey("When a task is launched and is killed", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		getter := newFakeGetter()
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
			isolateGetter:  fakeGetterFactory(getter),
		}
		task, err := skylab.LaunchTask(ctx, &request.Args{})
		So(err, ShouldBeNil)
		swarming.setTaskState("KILLED")

		Convey("no results are reported.", func() {
			res, err := task.FetchResults(ctx)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res.LifeCycle, ShouldEqual, test_platform.TaskState_LIFE_CYCLE_ABORTED)
			So(res.Result, ShouldBeNil)

			So(getter.getCalls, ShouldHaveLength, 0)
		})
	})
}

func TestMissingIsolate(t *testing.T) {
	Convey("When a task is launched, completes and is missing an isolated output", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		getter := newFakeGetter()
		skylab := &rawSwarmingSkylabClient{
			swarmingClient: swarming,
			isolateGetter:  fakeGetterFactory(getter),
		}
		task, err := skylab.LaunchTask(ctx, &request.Args{})
		So(err, ShouldBeNil)
		swarming.setTaskState("COMPLETED")
		swarming.setIsolatedHex("")

		Convey("no results are reported.", func() {
			res, err := task.FetchResults(ctx)
			So(err, ShouldBeNil)
			So(res, ShouldNotBeNil)
			So(res.LifeCycle, ShouldEqual, test_platform.TaskState_LIFE_CYCLE_COMPLETED)
			So(res.Result, ShouldBeNil)

			So(getter.getCalls, ShouldHaveLength, 0)
		})
	})
}
