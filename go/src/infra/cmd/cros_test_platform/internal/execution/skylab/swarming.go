// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package skylab contains the logic for running individual test tasks.

package skylab

import (
	"bytes"
	"context"
	"fmt"

	"infra/libs/skylab/request"

	"github.com/golang/protobuf/jsonpb"
	"go.chromium.org/chromiumos/infra/proto/go/test_platform/skylab_test_runner"
	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/isolated"
	"go.chromium.org/luci/common/logging"

	"infra/cmd/cros_test_platform/internal/execution/isolate"
	"infra/cmd/cros_test_platform/internal/execution/swarming"
)

type rawSwarmingClient struct {
	swarmingClient swarming.Client
	isolateGetter  isolate.GetterFactory
}

func NewRawSwarmingClient() Client {
	return &rawSwarmingClient{}
}

type rawSwarmingTaskReference struct {
	rawSwarmingClient
	swarmingTaskID string
	url            string
}

func (t *rawSwarmingTaskReference) URL() string {
	return t.url
}

func (c *rawSwarmingClient) ValidateArgs(ctx context.Context, args *request.Args) (bool, error) {
	dims, err := args.StaticDimensions()
	if err != nil {
		return false, errors.Annotate(err, "validate dependencies").Err()
	}
	exists, err := c.swarmingClient.BotExists(ctx, dims)
	if err != nil {
		return false, errors.Annotate(err, "validate dependencies").Err()
	}
	if !exists {
		logging.Warningf(ctx, "Dependency validation failed for %s: no bot exists with dimensions %+v.", args.Cmd.TaskName, dims)
	}
	return exists, nil
}

func (c *rawSwarmingClient) LaunchTask(ctx context.Context, args *request.Args) (TaskReference, error) {
	req, err := args.SwarmingNewTaskRequest()
	if err != nil {
		return nil, errors.Annotate(err, "launch attempt for %s", args.Cmd.TaskName).Err()
	}
	resp, err := c.swarmingClient.CreateTask(ctx, req)
	if err != nil {
		return nil, errors.Annotate(err, "launch attempt for %s", args.Cmd.TaskName).Err()
	}
	url := c.swarmingClient.GetTaskURL(resp.TaskId)
	return &rawSwarmingTaskReference{
		swarmingTaskID: resp.TaskId,
		url:            url,
	}, nil
}

func (t *rawSwarmingTaskReference) GetResults(ctx context.Context) (*FetchResultsResponse, error) {
	results, err := t.swarmingClient.GetResults(ctx, []string{t.swarmingTaskID})
	if err != nil {
		return nil, errors.Annotate(err, "fetch results for task %s", t.swarmingTaskID).Err()
	}
	result, err := unpackResult(results, t.swarmingTaskID)
	if err != nil {
		return nil, errors.Annotate(err, "fetch results for task %s", t.swarmingTaskID).Err()
	}

	lc, err := swarming.AsLifeCycle(result.State)
	if err != nil {
		return nil, errors.Annotate(err, "fetch results for task %s", t.swarmingTaskID).Err()
	}

	resp := &FetchResultsResponse{
		LifeCycle: lc,
	}

	if lifeCyclesWithResults[lc] {
		r, err := extractResult(ctx, result, t.isolateGetter)
		if err != nil {
			return nil, errors.Annotate(err, "fetch results for task %s", t.swarmingTaskID).Err()
		}
		resp.Result = r
	}
	return resp, nil
}

func unpackResult(results []*swarming_api.SwarmingRpcsTaskResult, taskID string) (*swarming_api.SwarmingRpcsTaskResult, error) {
	if len(results) != 1 {
		return nil, errors.Reason("expected 1 result for task id %s, got %d", taskID, len(results)).Err()
	}

	result := results[0]
	if result.TaskId != taskID {
		return nil, errors.Reason("expected result for task id %s, got %s", taskID, result.TaskId).Err()
	}

	return result, nil
}

const resultsFileName = "results.json"

func extractResult(ctx context.Context, sResult *swarming_api.SwarmingRpcsTaskResult, gf isolate.GetterFactory) (*skylab_test_runner.Result, error) {
	if sResult == nil {
		return nil, errors.Reason("get result: nil swarming result").Err()
	}

	taskID := sResult.TaskId
	outputRef := sResult.OutputsRef
	if outputRef == nil {
		return nil, fmt.Errorf("get result for task %s: task has no output ref", taskID)
	}

	getter, err := gf(ctx, outputRef.Isolatedserver)
	if err != nil {
		return nil, errors.Annotate(err, "get result").Err()
	}

	logging.Debugf(ctx, "fetching result for task %s from isolate ref %+v", taskID, outputRef)
	content, err := getter.GetFile(ctx, isolated.HexDigest(outputRef.Isolated), resultsFileName)
	if err != nil {
		return nil, errors.Annotate(err, "get result for task %s", taskID).Err()
	}

	var r skylab_test_runner.Result

	err = jsonpb.Unmarshal(bytes.NewReader(content), &r)
	if err != nil {
		return nil, errors.Annotate(err, "get result for task %s", taskID).Err()
	}

	return &r, nil
}
