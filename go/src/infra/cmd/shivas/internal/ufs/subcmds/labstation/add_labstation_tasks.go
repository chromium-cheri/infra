// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package labstation

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"infra/cmd/shivas/site"
	"infra/cros/recovery"
	"infra/libs/skylab/buildbucket"
	"infra/libs/skylab/buildbucket/labpack"
	swarming "infra/libs/swarming"
	ufspb "infra/unifiedfleet/api/v1/models"
)

// CreateLabstationDeployTask creates a task using either the paris or legacy flow to deploy a labstation.
func (c *addLabstation) createLabstationDeployTask(ctx context.Context, tc *swarming.TaskCreator, lse *ufspb.MachineLSE, e site.Environment, host string) error {
	if err := c.ensureBBClient(ctx); err != nil {
		return errors.Annotate(err, "deploy labstation").Err()
	}
	var task *swarming.TaskInfo
	if c.paris {
		var dErr error
		task, dErr = scheduleDeployBuilder(ctx, c.bbClient, e, host)
		if dErr != nil {
			return errors.Annotate(err, "deploy labstation").Err()
		}
	}

	var err error
	task, err = tc.DeployDut(ctx, lse.Name, lse.GetMachines()[0], defaultSwarmingPool, c.deployTaskTimeout, c.deployActions, c.deployTags, nil)
	if err != nil {
		return errors.Annotate(err, "deployLabstation").Err()
	}

	fmt.Printf("Triggered Deploy task for Labstation %s. Follow the deploy job at %s\n", lse.GetName(), task.TaskURL)
	return nil
}

// EnsureBBClient creates a buildbucket client if permitted. It successfully does nothing if a buildbucket client already exists.
func (c *addLabstation) ensureBBClient(ctx context.Context) error {
	if c.bbClient != nil {
		// We already initialized the client.
		return nil
	}
	if !c.paris {
		return fmt.Errorf("ensure bb client: buildbucket Client requested but -paris was not passed")
	}
	bc, err := buildbucket.NewClient(ctx, c.authFlags, site.DefaultPRPCOptions, "chromeos", "labpack", "labpack")
	if err != nil {
		return errors.Annotate(err, "ensure bb client").Err()
	}
	c.bbClient = bc
	return nil
}

// ScheduleDeployBuilder schedules a labpack deploy builder. It returns a description of the buildbucket task and an error value.
func scheduleDeployBuilder(ctx context.Context, bc buildbucket.Client, e site.Environment, host string) (*swarming.TaskInfo, error) {
	p := &labpack.Params{
		UnitName:       host,
		TaskName:       string(recovery.TaskNameDeploy),
		EnableRecovery: true,
		AdminService:   e.AdminService,
		// NOTE: We use the UFS service, not the Inventory service here.
		InventoryService: e.UnifiedFleetService,
		NoStepper:        false,
		NoMetrics:        false,
		// TODO(gregorynisbet): Pass config file to labpack task.
		Configuration: "",
	}
	taskID, err := labpack.ScheduleTask(ctx, bc, p)
	if err != nil {
		return nil, err
	}
	taskInfo := &swarming.TaskInfo{
		// Use an ID format that makes it extremely obvious that we're dealing with a
		// buildbucket invocation number rather than a swarming task.
		ID:      fmt.Sprintf("buildbucket:%d", taskID),
		TaskURL: bc.BuildURL(taskID),
	}
	return taskInfo, nil
}
