// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package recovery provides ability to run recovery tasks against on the target units.
package recovery

import (
	"context"
	"log"

	"go.chromium.org/luci/common/errors"

	action_config "infra/cros/recovery/internal/action/config"
	"infra/cros/recovery/internal/strategy"
	"infra/cros/recovery/internal/tlw"
)

// Recovery holds info for recovery tasks which include DUTs info, input parameters.
type Recovery struct {
	inArgs    *InputArgs
	tlwAccess tlw.Access
	// Map of the DUTs present in setup.
	hosts  map[string]*tlw.Dut
	config *action_config.Config
}

// NewRecovery init process for Recovery instance.
// Process includes:
//   - Verification of input data.
//   - Collect DUTs info.
//   - Load execution plan for required task with verification.
// 	 - Send DUTs info to inventory.
func RunRecovery(ctx context.Context, inArgs *InputArgs, tlwAccess tlw.Access) error {
	r := &Recovery{
		inArgs:    inArgs,
		tlwAccess: tlwAccess,
		hosts:     make(map[string]*tlw.Dut),
	}
	// Steps
	// Verification of init data.
	err := r.verifyInitData()
	if err != nil {
		return errors.Annotate(err, "Run recovery").Err()
	}
	// Get list of resources will involved in the process
	resourceNames, err := r.tlwAccess.ListResourcesForUnit(ctx, r.inArgs.Unit)
	if err != nil {
		return errors.Annotate(err, "Run recovery").Err()
	}
	// Load execution configs
	// TODO (otabek@): Add logic to verify the config and plans.
	if err := r.readConfigs(); err != nil {
		return errors.Annotate(err, "Run recovery").Err()
	}
	for _, resourceName := range resourceNames {
		log.Printf("Run recovery %q: started", resourceName)
		dut, err := r.tlwAccess.GetDut(ctx, resourceName)
		if err != nil {
			return errors.Annotate(err, "Run recovery").Err()
		}
		r.hosts[resourceName] = dut
		for _, planName := range r.planToExecute() {
			plan, err := r.config.Plan(planName)
			if err != nil {
				return errors.Annotate(err, "Run recovery").Err()
			}
			err = r.runStrategyPlan(ctx, plan, dut)
			if err != nil {
				return errors.Annotate(err, "Run recovery").Err()
			}
		}
	}
	// TODO (otabek@): Add logic to update DUTs info to inventory.
	return nil
}

func (r *Recovery) planToExecute() []string {
	// TODO (otabek@): Generate list of plans based task name and DUT info.
	return []string{action_config.PlanVerifyDUTWithServo}
}

// runStrategyPlan creates new Strategy for each plan and execute them.
func (r *Recovery) runStrategyPlan(ctx context.Context, plan *action_config.Plan, dut *tlw.Dut) error {
	sd := &strategy.Strategy{
		Plan:      plan,
		Dut:       dut,
		TlwAccess: r.tlwAccess,
	}
	err := strategy.RunStrategy(ctx, sd)
	return errors.Annotate(err, "Run strategy %q", plan.Name).Err()
}

// Read recovery plan with minimal verifier list from API or config file.
// Register all Actions to the Strategy.
// Generate custom Actions by config file if required.
func (r *Recovery) readConfigs() error {
	// TODO (otabek@): add implementation to read config from provided path
	r.config = action_config.Default()
	return nil
}

func (r *Recovery) verifyInitData() error {
	if r.inArgs == nil {
		return errors.Reason("Input parameters is not provided").Err()
	}
	if r.inArgs.Unit == "" {
		return errors.Reason("Unit is not provide in input parameters").Err()
	}
	if r.inArgs.TaskName == "" {
		return errors.Reason("TaskName is not specified in input parameters").Err()
	}
	if r.tlwAccess == nil {
		return errors.Reason("TlwAccess point is not provided").Err()
	}
	return nil
}

// TaskType represents name of the task to run on the target unit.
type TaskType string

const (
	// Run verification without attempts to recover the device.
	TaskTypeVerify TaskType = "verify"
	// Run verification and try to recover it if verification failed.
	TaskTypeRepair TaskType = "repair"
)

// InputArgs provide input arguments for recovery process.
type InputArgs struct {
	// Task executed the unit.
	TaskName TaskType
	// Unit represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	Unit string
}
