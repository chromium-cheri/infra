// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package scheduke contains the implementation to use Scheduke as a task
// scheduler.
package scheduke

import (
	"context"
	"fmt"
	"strconv"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/common"
	"infra/libs/fleet/scheduling/api"
)

// schedukeAPI implements api.TaskSchedulingAPI.
//
// The struct itself doesn't need to be public.
type schedukeAPI struct {
	client *common.SchedukeClient
}

// NewForCLI constructs a new TaskSchedulingAPI for use in a CLI.
func NewForCLI(ctx context.Context, pool string, authOpts auth.Options) (api.TaskSchedulingAPI, error) {
	dev := pool == common.SchedukeDevPool
	c, err := common.NewSchedukeClientForEnv(ctx, dev, authOpts)
	if err != nil {
		return nil, errors.Annotate(err, "initializing Scheduke client").Err()
	}
	return &schedukeAPI{client: c}, nil
}

// NewForAutomation constructs a new TaskSchedulingAPI for use from automation.
func NewForAutomation(ctx context.Context, pool string) (api.TaskSchedulingAPI, error) {
	c, err := common.NewSchedukeClient(ctx, pool, false)
	if err != nil {
		return nil, errors.Annotate(err, "initializing Scheduke client").Err()
	}
	return &schedukeAPI{client: c}, nil
}

// ScheduleTask takes a ScheduleTaskRequest and returns a Task.
//
// ScheduleTask parses the ScheduleTaskRequest into a BuildBucket request and
// sends it to Scheduke for task scheduling.
func (s *schedukeAPI) ScheduleTask(_ context.Context, req *api.ScheduleTaskRequest) (*api.Task, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.Annotate(err, "validating request").Err()
	}
	bbReq := req.GetBuildbucketRequest()
	name := req.GetDeviceName()
	pool := req.GetConfig().GetSchedukeBackend().GetPool()
	schedukeReq, err := s.client.AdminTaskReqToSchedukeReq(bbReq, name, pool)
	if err != nil {
		return nil, errors.Annotate(err, "generating Scheduke request for admin task").Err()
	}
	resp, err := s.client.ScheduleExecution(schedukeReq)
	taskID, ok := resp.GetIds()[common.SchedukeTaskKey]
	if !ok {
		return nil, fmt.Errorf("response %v from Scheduke did not include an ID for the requested admin task", resp)
	}
	return &api.Task{
		Id:  fmt.Sprintf("%d", taskID),
		Url: "",
	}, nil
}

// CancelTasks takes a CancelTasksRequest and returns error if encountered.
func (s *schedukeAPI) CancelTasks(_ context.Context, req *api.CancelTasksRequest) error {
	if err := req.Validate(); err != nil {
		return errors.Annotate(err, "validating request").Err()
	}
	intIDs := make([]int64, len(req.GetTaskIds()))
	for i, id := range req.GetTaskIds() {
		intID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			return errors.Annotate(err, "converting task ID %s to int64", id).Err()
		}
		intIDs[i] = intID
	}
	err := s.client.CancelTasks(intIDs, nil, nil)
	if err != nil {
		return errors.Annotate(err, "sending task cancellation request to Scheduke").Err()
	}
	return nil
}

// ShouldUseDM determines if the caller should use Device Manager or not.
func (s *schedukeAPI) ShouldUseDM(_ context.Context, req *api.ShouldUseDMRequest) (bool, error) {
	if err := req.Validate(); err != nil {
		return false, errors.Annotate(err, "validating request").Err()
	}
	useDM, err := s.client.ShouldUseDM(req.GetConfig().GetSchedukeBackend().GetPool())
	if err != nil {
		return false, errors.Annotate(err, "checking Gerrit to see if should use DM").Err()
	}
	return useDM, nil
}
