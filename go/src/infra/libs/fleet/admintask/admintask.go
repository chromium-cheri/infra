// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package admintask provides functions for scheduling admin tasks.
package admintask

import (
	"context"

	"go.chromium.org/infra/libs/skylab/buildbucket"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/libs/fleet/device"
	schedulingapi "go.chromium.org/infra/libs/fleet/scheduling/api"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

const (
	ClientTag = "client:fleet-admin-lib"
)

// Client holds the necessary clients and configuration for scheduling autorepair tasks.
type Client struct {
	UFSClient               ufsAPI.FleetClient
	BBClient                buildbucket.Client
	SchedukeClient          schedulingapi.TaskSchedulingAPI
	AdminServiceAddress     string                  // Network address of the admin service
	InventoryServiceAddress string                  // Network address of the inventory service. i.e. UFS
	InventoryNamespace      string                  // Namespace to use for inventory operations
	Version                 buildbucket.CIPDVersion // CIPD version to use for the task
}

// internal, generic params for admin tasks.
type Task struct {
	Name            string
	AllowRecovery   bool
	UpdateInventory bool
	ExtraTags       []string
}

// RepairTaskOptions holds the params for scheduling a repair task.
type RepairTaskOptions struct {
	Task
	RealBuilderName string
	BuilderBucket   string
	DeepRepair      bool
}

type ScheduleTaskResult struct {
	TaskURL string
	// relevant fields, e.g., TaskID, BuildID, etc
}

func (c *Client) ScheduleRepairTask(
	ctx context.Context,
	dutName string,
	t *RepairTaskOptions,
) (result *ScheduleTaskResult, err error) {

	di, err := device.GetDeviceInfo(ctx, c.UFSClient, dutName)
	if err != nil {
		return nil, errors.Annotate(err, "failed to get device info").Err()
	}

	url, _, err := buildbucket.CreateTask(
		ctx,
		c.BBClient,
		c.SchedukeClient,
		c.Version,
		&buildbucket.Params{
			UnitName:           dutName,
			UnitID:             di.ID,
			TaskName:           t.Name,
			BuilderName:        t.RealBuilderName,
			BuilderBucket:      t.BuilderBucket,
			EnableRecovery:     t.AllowRecovery,
			AdminService:       c.AdminServiceAddress,
			InventoryService:   c.InventoryServiceAddress,
			InventoryNamespace: c.InventoryNamespace,
			UpdateInventory:    t.UpdateInventory,
			ExtraTags:          t.ExtraTags,
		},
		ClientTag,
	)

	if err != nil {
		return nil, errors.Annotate(err, "failed to create task").Err()
	}
	result = &ScheduleTaskResult{
		TaskURL: url,
	}
	return result, nil
}
