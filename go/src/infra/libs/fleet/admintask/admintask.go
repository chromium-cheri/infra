// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package admintask provides functions for scheduling admin tasks.
package admintask

import (
	"context"

	"go.chromium.org/infra/libs/fleet/device"
	schedulingapi "go.chromium.org/infra/libs/fleet/scheduling/api"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
	"go.chromium.org/luci/common/errors"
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
	AllowRecovery   bool
	UpdateInventory bool
	ExtraTags       []string
	BuilderName     string
	BuilderBucket   string
}

// RepairTaskOptions holds the params for scheduling a repair task.
type RepairTaskOptions struct {
	Task
	DeepRepair bool
	OnlyVerify bool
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

	builderName, taskName := GetBuilderAndTaskName(t.BuilderName, t.OnlyVerify, t.DeepRepair)

	hive := ufsUtil.GetHiveForDut(dutName, GetHive(ctx, c.UFSClient, dutName))
	realBuilderName := buildbucket.BuilderNamePerHive(builderName, hive)

	c.InventoryNamespace = ReadContextNamespace(ctx, ufsUtil.OSNamespace)
	if c.InventoryNamespace == ufsUtil.OSPartnerNamespace {
		// Partner do not have options with stable version.
		c.AdminServiceAddress = ""
	}

	if !buildbucket.IfUseScheduke(realBuilderName) {
		c.SchedukeClient = nil
	}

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
			TaskName:           taskName,
			BuilderName:        realBuilderName,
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
