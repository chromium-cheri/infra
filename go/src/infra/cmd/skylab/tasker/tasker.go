// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package tasker implements a client for creating skylab-swarming tasks and
// getting their results.
package tasker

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

// Client is a swarming client for creating tasks and waiting for their results,
// that includes retries for transient service errors.
type Client struct {
	SwarmingService *swarming.Service
}

// NewClient returns a new client.
func NewClient(s *swarming.Service) *Client {
	return &Client{s}
}

// CreateTask creates a swarming task based on the given request.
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

// GetResults gets results for the tasks with given IDs.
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
