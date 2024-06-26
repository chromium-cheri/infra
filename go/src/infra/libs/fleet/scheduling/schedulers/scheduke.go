// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package schedulers contains implementors of the TaskSchedulingAPI interface.
package schedulers

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.chromium.org/luci/auth"
	buildbucketpb "go.chromium.org/luci/buildbucket/proto"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/common"
	"infra/libs/fleet/scheduling/api"
)

const schedukeTaskSwarmingTagKey = "scheduke-admin-task"

// schedukeAPI implements api.TaskSchedulingAPI.
type schedukeAPI struct {
	client *common.SchedukeClient
	pool   string
}

// NewSchedukeClientForCLI constructs a new Scheduke TaskSchedulingAPI for use
// in a CLI.
func NewSchedukeClientForCLI(ctx context.Context, pool string, authOpts auth.Options) (api.TaskSchedulingAPI, error) {
	dev := pool == common.SchedukeDevPool
	c, err := common.NewSchedukeClientForEnv(ctx, dev, authOpts)
	if err != nil {
		return nil, errors.Annotate(err, "initializing Scheduke client").Err()
	}
	return &schedukeAPI{
		client: c,
		pool:   pool,
	}, nil
}

// NewSchedukeClientForAutomation constructs a new Scheduke TaskSchedulingAPI
// for use from automation.
func NewSchedukeClientForAutomation(ctx context.Context, pool string) (api.TaskSchedulingAPI, error) {
	c, err := common.NewSchedukeClient(ctx, pool, false)
	if err != nil {
		return nil, errors.Annotate(err, "initializing Scheduke client").Err()
	}
	return &schedukeAPI{
		client: c,
		pool:   pool,
	}, nil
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
	schedukeTagVal := fmt.Sprintf("%s-%d", name, time.Now().UnixMicro())
	bbReq.Tags = append(bbReq.GetTags(), &buildbucketpb.StringPair{
		Key:   schedukeTaskSwarmingTagKey,
		Value: schedukeTagVal,
	})
	schedukeReq, err := s.client.AdminTaskReqToSchedukeReq(bbReq, name, s.pool)
	if err != nil {
		return nil, errors.Annotate(err, "generating Scheduke request for admin task").Err()
	}
	resp, err := s.client.ScheduleExecution(schedukeReq)
	if err != nil {
		return nil, errors.Annotate(err, "scheduling execution request on Scheduke").Err()
	}
	taskID, ok := resp.GetIds()[common.SchedukeTaskKey]
	if !ok {
		return nil, fmt.Errorf("response %v from Scheduke did not include an ID for the requested admin task", resp)
	}
	return &api.Task{
		Id:  fmt.Sprintf("%d", taskID),
		Url: fmt.Sprintf("https://chromeos-swarming.appspot.com/tasklist?f=%s:%s", schedukeTaskSwarmingTagKey, schedukeTagVal),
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
func (s *schedukeAPI) ShouldUseDM() (bool, error) {
	useDM, err := s.client.ShouldUseDM(s.pool)
	if err != nil {
		return false, errors.Annotate(err, "checking Gerrit to see if should use DM").Err()
	}
	return useDM, nil
}
