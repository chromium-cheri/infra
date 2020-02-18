// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skylab

import (
	"context"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"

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

func TestNonExistentBot(t *testing.T) {
	Convey("When arguments ask for a non-existent bot", t, func() {
		ctx := context.Background()
		swarming := newFakeSwarming()
		swarming.setCannedBotExistsResponse(false)
		skylab := &Client{
			Swarming: swarming,
		}
		Convey("the validation fails.", func() {
			exists, err := skylab.ValidateArgs(ctx, &request.Args{})
			So(err, ShouldBeNil)
			So(exists, ShouldBeFalse)
		})
	})
}
