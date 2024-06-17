// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scheduke

import (
	"context"
	"errors"

	schedukeapi "go.chromium.org/chromiumos/config/go/test/scheduling"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	"infra/libs/fleet/scheduling/api"
)

// schedukeTaskSchedulingApi implements api.TaskSchedulingApi.
//
// The struct itself doesn't need to be public.
type schedukeTaskSchedulingApi struct{}

// New constructs a new api.TaskSchedulingApi with Scheduke Service backend.
func New() (api.TaskSchedulingApi, error) {
	return &schedukeTaskSchedulingApi{}, nil
}

// schedukeServiceClient interfaces the Scheduke service client.
type schedukeServiceClient interface {
	ScheduleBuildReqToSchedukeReq(bbReq *buildbucketpb.ScheduleBuildRequest) (*schedukeapi.KeyedTaskRequestEvents, error)
	CancelTasks(taskStateIDs []int64, users, deviceNames []string) error
}

// ScheduleTask takes a ScheduleTaskRequest and returns a Task.
//
// ScheduleTask parses the ScheduleTaskRequest into a BuildBucket request and
// sends it to Scheduke for task scheduling.
func (g *schedukeTaskSchedulingApi) ScheduleTask(ctx context.Context, req *api.ScheduleTaskRequest) (*api.Task, error) {
	return nil, errors.New("not implemented")
}

// CancelTasks takes a CancelTasksRequest and returns error if encountered.
func (g *schedukeTaskSchedulingApi) CancelTasks(ctx context.Context, req *api.CancelTasksRequest) error {
	return errors.New("not implemented")
}
