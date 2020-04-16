// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"context"
	"fmt"
	"time"

	"infra/cmd/skylab/internal/site"
	"infra/libs/skylab/swarming"
	"infra/libs/skylab/worker"

	swarming_api "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/errors"
)

// TaskCreator creates Swarming tasks
type TaskCreator struct {
	Client      *swarming.Client
	Environment site.Environment
}

// RepairTask creates admin_repair task for particular DUT
func (tc *TaskCreator) RepairTask(ctx context.Context, host string, customTags []string, expirationSec int) (taskID string, err error) {
	c := worker.Command{
		TaskName: "admin_repair",
	}
	c.Config(tc.Environment.Wrapped())
	command := c.Args()

	taskID, err = createTaskParams{
		name: "admin_repair",
		dims: map[string]string{
			"pool":     "ChromeOSSkylab",
			"dut_name": host,
		},
		command:         command,
		durationSec:     5400,
		waitForCapacity: true,
		tags: map[string]string{
			"log_location": c.LogDogAnnotationURL,
			"luci_project": tc.Environment.LUCIProject,
			"pool":         "ChromeOSSkylab",
			"skylab-tool":  "repair",
		},
		priority: 25,
	}.createTask(ctx, tc)
	return
}

// LeaseByHostnameTask creates lease_task for particular DUT
func (tc *TaskCreator) LeaseByHostnameTask(ctx context.Context, host string, durationSec int, reason string) (taskID string, err error) {
	taskID, err = createTaskParams{
		name: "lease task",
		dims: map[string]string{
			"pool":     "ChromeOSSkylab",
			"dut_name": host,
		},
		// TODO(gregorynisbet): investigate removing entries in
		// tags that are redundant given dimensions.
		tags: map[string]string{
			"pool":        "ChromeOSSkylab",
			"skylab-tool": "lease",
			// This quota account specifier is only relevant for DUTs that are
			// in the prod skylab DUT_POOL_QUOTA pool; it is irrelevant and
			// harmless otherwise.
			"qs_account":   "leases",
			"lease-by":     "hostname",
			"dut-name":     host,
			"lease-reason": reason,
		},
		durationSec: 5400,
		command:     []string{"/bin/sh", "-c", `while true; do sleep 60; echo "(model): Zzz..."; done`},
	}.createTask(ctx, tc)
	return
}

// LeaseByModelTask creates a lease_task targeted at a particular model, with optional additional dimensions
func (tc *TaskCreator) LeaseByModelTask(ctx context.Context, model string, dims map[string]string, durationSec int, reason string) (taskID string, err error) {
	taskID, err = createTaskParams{
		name: "lease task",
		dims: rightUnion(dims, map[string]string{
			"pool":        "ChromeOSSkylab",
			"label-model": model,
			// We need to make sure we don't disturb DUT_POOL_CTS, so for now by-model leases
			// can only target DUT_POOL_QUOTA.
			"label-pool": "DUT_POOL_QUOTA",
			// Getting an unhealthy DUT is a horrible user experience, so we make sure
			// that only ready DUTs are leasable by model.
			"dut_state": "READY",
		}),
		tags: map[string]string{
			// TODO(gregorynisbet): I think this label is redundant, but it
			// was present in the original.
			"pool":        "ChromeOSSkylab",
			"skylab-tool": "lease",
			// This quota account specifier is only relevant for DUTs that are
			// in the prod skylab DUT_POOL_QUOTA pool; it is irrelevant and
			// harmless otherwise.
			"qs_account":   "leases",
			"lease-by":     "model",
			"lease-reason": reason,
		},
		command: []string{
			"/bin/sh", "-c", `while true; do sleep 60; echo "(model): Zzz..."; done`,
		},
		durationSec: 5400,
	}.createTask(ctx, tc)
	return
}

// createTaskParams is a bundle of configuration parameters for a swarming task.
type createTaskParams struct {
	name            string
	dims            map[string]string
	tags            map[string]string
	command         []string
	durationSec     int
	waitForCapacity bool
	priority        int
}

func (p createTaskParams) getPriority() int64 {
	if p.priority == 0 {
		return 15
	}
	return int64(p.priority)
}

// createTask takes a context, and a swarming client/environment pair, creates a task, and
// runs it. createTask returns a TaskID if task creation was successful, and an error otherwise.
func (p createTaskParams) createTask(ctx context.Context, tc *TaskCreator) (string, error) {
	slices := []*swarming_api.SwarmingRpcsTaskSlice{{
		// TODO(gregorynisbet): revisit hardcoded constants
		ExpirationSecs: 10 * 60,
		Properties: &swarming_api.SwarmingRpcsTaskProperties{
			Command:              p.command,
			Dimensions:           convertDimensions(p.dims),
			ExecutionTimeoutSecs: int64(p.durationSec),
		},
		WaitForCapacity: p.waitForCapacity,
	}}
	req := &swarming_api.SwarmingRpcsNewTaskRequest{
		Name:           p.name,
		Tags:           convertTags(p.tags),
		TaskSlices:     slices,
		Priority:       p.getPriority(),
		ServiceAccount: tc.Environment.ServiceAccount,
	}
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	resp, err := tc.Client.CreateTask(ctx, req)
	if err != nil {
		return "", errors.Annotate(err, "lease by model task").Err()
	}
	return resp.TaskId, nil
}

// convertDimensions takes a map and converts it into a string pair.
func convertDimensions(m map[string]string) []*swarming_api.SwarmingRpcsStringPair {
	var out []*swarming_api.SwarmingRpcsStringPair
	for k, v := range m {
		out = append(out, &swarming_api.SwarmingRpcsStringPair{Key: k, Value: v})
	}
	return out
}

// convertTags takes a map and converts it to a slice of strings in
// swarming dimension format.
func convertTags(m map[string]string) []string {
	var out []string
	for k, v := range m {
		out = append(out, fmt.Sprintf("%s:%s", k, v))
	}
	return out
}

// rightUnion performs a right-biased union of maps.
// If the same key appears multiple times, the rightmost value wins.
func rightUnion(maps ...map[string]string) map[string]string {
	var out = make(map[string]string)
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}
