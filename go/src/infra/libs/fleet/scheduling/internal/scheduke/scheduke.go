// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package scheduke contains the implementation to use Scheduke as a task
// scheduler.
package scheduke

import (
	"context"
	"errors"
	"fmt"

	schedukeapi "go.chromium.org/chromiumos/config/go/test/scheduling"
	"go.chromium.org/luci/auth"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"

	"infra/cros/cmd/common_lib/common"
	"infra/libs/fleet/scheduling/api"
)

// schedukeAPI implements api.TaskSchedulingAPI.
//
// The struct itself doesn't need to be public.
type schedukeAPI struct {
	client *common.SchedukeClient
}

// New constructs a new api.TaskSchedulingAPI with Scheduke Service backend.
func New(ctx context.Context, env api.Environment, authOpts auth.Options) (api.TaskSchedulingAPI, error) {
	sc, err := common.NewSchedukeClientForEnv(ctx, isDev(env), authOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create new client: %w", err)
	}
	return &schedukeAPI{
		client: sc,
	}, nil
}

// schedukeServiceClient interfaces the Scheduke service client.
type schedukeServiceClient interface {
	AdminTaskReqToSchedukeReq(bbReq *buildbucketpb.ScheduleBuildRequest, deviceName, pool string) (*schedukeapi.KeyedTaskRequestEvents, error)
	CancelTasks(taskStateIDs []int64, users, deviceNames []string) error
	ShouldUseDM(pool string) (bool, error)
}

// ScheduleTask takes a ScheduleTaskRequest and returns a Task.
//
// ScheduleTask parses the ScheduleTaskRequest into a BuildBucket request and
// sends it to Scheduke for task scheduling.
func (g *schedukeAPI) ScheduleTask(ctx context.Context, req *api.ScheduleTaskRequest) (*api.Task, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	res, err := g.client.AdminTaskReqToSchedukeReq(
		req.GetBuildbucketRequest(),
		req.GetDeviceName(),
		req.GetConfig().GetSchedukeBackend().GetPool(),
	)
	if err != nil {
		return nil, err
	}

	fmt.Println(res)

	return nil, nil
}

// CancelTasks takes a CancelTasksRequest and returns error if encountered.
func (g *schedukeAPI) CancelTasks(ctx context.Context, req *api.CancelTasksRequest) error {
	return errors.New("not implemented")
}

// ShouldUseDM takes a ShouldUseDMRequest and returns error if encountered.
func (g *schedukeAPI) ShouldUseDM(ctx context.Context, req *api.ShouldUseDMRequest) (bool, error) {
	return g.client.ShouldUseDM(req.GetConfig().GetSchedukeBackend().GetPool())
}

// isDev determines whether the environment should be routed to the dev
// environment or not.
func isDev(env api.Environment) bool {
	if env == api.Environment_ENV_PRODUCTION {
		return false
	}
	return true
}
