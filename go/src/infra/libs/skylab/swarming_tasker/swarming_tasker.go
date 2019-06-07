// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package swarming_tasker implements a client for creating skylab-swarming tasks and
// getting their results.
package swarming_tasker

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/retry"
	"go.chromium.org/luci/common/retry/transient"
	"google.golang.org/api/googleapi"
)

// Client is a swarming client for creating tasks and waiting for their results.
type Client struct {
	SwarmingService *swarming.Service
}

// Environment defines skylab-swarming environment variables.
type Environment interface {
	SwarmingService() string
}

// New creates a new tasker client, with given http client and
// environment variables.
func New(ctx context.Context, h *http.Client, e Environment) (*Client, error) {
	service, err := newSwarmingService(ctx, h, e)
	if err != nil {
		return nil, err
	}
	return &Client{service}, nil
}

const swarmingAPISuffix = "_ah/api/swarming/v1/"

func newSwarmingService(ctx context.Context, h *http.Client, e Environment) (*swarming.Service, error) {
	s, err := swarming.New(h)
	if err != nil {
		return nil, errors.Annotate(err, "create swarming client").Err()
	}

	s.BasePath = e.SwarmingService() + swarmingAPISuffix
	return s, nil
}

// CreateTask creates a swarming task based on the given request,
// retrying transient errors.
func (c *Client) CreateTask(ctx context.Context, req *swarming.SwarmingRpcsNewTaskRequest) (*swarming.SwarmingRpcsTaskRequestMetadata, error) {
	var resp *swarming.SwarmingRpcsTaskRequestMetadata
	createTask := func() error {
		var err error
		resp, err = c.SwarmingService.Tasks.New(req).Context(ctx).Do()
		return err
	}

	if err := swarmingCallWithRetries(ctx, createTask); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetResults gets results for the tasks with given IDs,
// retrying transient errors.
func (c *Client) GetResults(ctx context.Context, IDs []string) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskResult, len(IDs))
	for i, ID := range IDs {
		var r *swarming.SwarmingRpcsTaskResult
		getResult := func() error {
			var err error
			r, err = c.SwarmingService.Task.Result(ID).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, getResult); err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("get swarming result for task %s", ID)).Err()
		}
		results[i] = r
	}
	return results, nil
}

// GetResultsForTags gets results for tasks that match all the given tags,
// retrying transient errors.
func (c *Client) GetResultsForTags(ctx context.Context, tags []string) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	var results *swarming.SwarmingRpcsTaskList
	getResults := func() error {
		var err error
		results, err = c.SwarmingService.Tasks.List().Tags(tags...).Context(ctx).Do()
		return err
	}
	if err := swarmingCallWithRetries(ctx, getResults); err != nil {
		return nil, errors.Annotate(err, fmt.Sprintf("get swarming result for tags %s", tags)).Err()
	}

	return results.Items, nil
}

// GetRequests gets the task requests for the given task IDs,
// retrying transient errors.
func (c *Client) GetRequests(ctx context.Context, IDs []string) ([]*swarming.SwarmingRpcsTaskRequest, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	requests := make([]*swarming.SwarmingRpcsTaskRequest, len(IDs))
	for i, ID := range IDs {
		var request *swarming.SwarmingRpcsTaskRequest
		getRequest := func() error {
			var err error
			request, err = c.SwarmingService.Task.Request(ID).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, getRequest); err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("rerun task %s", ID)).Err()
		}
		requests[i] = request
	}
	return requests, nil
}

// GetTaskState gets the state of the given task,
// retrying transient errors.
func (c *Client) GetTaskState(ctx context.Context, ID string) (*swarming.SwarmingRpcsTaskStates, error) {
	var result *swarming.SwarmingRpcsTaskStates
	getState := func() error {
		var err error
		result, err = c.SwarmingService.Tasks.GetStates().TaskId(ID).Context(ctx).Do()
		return err
	}
	if err := swarmingCallWithRetries(ctx, getState); err != nil {
		return nil, errors.Annotate(err, fmt.Sprintf("get task state for task ID %s", ID)).Err()
	}
	return result, nil
}

// GetTaskOutputs gets the task outputs for the given IDs,
// retrying transient errors.
func (c *Client) GetTaskOutputs(ctx context.Context, IDs []string) ([]*swarming.SwarmingRpcsTaskOutput, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskOutput, len(IDs))
	for i, ID := range IDs {
		var result *swarming.SwarmingRpcsTaskOutput
		getResult := func() error {
			var err error
			result, err = c.SwarmingService.Task.Stdout(ID).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, getResult); err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("get swarming stdout for task %s", ID)).Err()
		}
		results[i] = result
	}
	return results, nil
}

// swarmingRetryableCodes defines error codes from swarming RPCs that are to be
// considered transient and retryable.
var swarmingRetryableCodes = map[int]bool{
	http.StatusInternalServerError: true, // 500
	http.StatusBadGateway:          true, // 502
	http.StatusServiceUnavailable:  true, // 503
	http.StatusGatewayTimeout:      true, // 504
	http.StatusInsufficientStorage: true, // 507
}

// swarmingRetryParams defines the retry strategy for handling transient errors
// from swarming RPCs.
func swarmingRetryParams() retry.Iterator {
	return &retry.ExponentialBackoff{
		Limited: retry.Limited{
			Delay:   500 * time.Millisecond,
			Retries: 5,
		},
		Multiplier: 2,
	}
}

// swarmingTagErrorIfTransient applies tags to swarming RPC errors that are
// transient and should be retried.
func swarmingTagErrorIfTransient(err error) error {
	if err == nil {
		return err
	}

	if e, ok := err.(net.Error); ok && e.Temporary() {
		return transient.Tag.Apply(err)
	}

	if e, ok := err.(*googleapi.Error); ok && swarmingRetryableCodes[e.Code] {
		return transient.Tag.Apply(err)
	}

	return err
}

// swarmingCallWithRetries calls the given function, retrying transient swarming
// errors, with swarming-appropriate backoff and delay.
func swarmingCallWithRetries(ctx context.Context, f func() error) error {
	taggedFunc := func() error {
		return swarmingTagErrorIfTransient(f())
	}
	return retry.Retry(ctx, transient.Only(swarmingRetryParams), taggedFunc, nil)
}
