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
	"infra/cros/recovery/tlw"
)

// Run runs the recovery tasks against the provide unit.
// Process includes:
//   - Verification of input data.
//   - Collect DUTs info.
//   - Load execution plan for required task with verification.
// 	 - Send DUTs info to inventory.
func Run(ctx context.Context, inArgs *InputArgs, tlwAccess tlw.Access) error {
	// Verification of init data.
	err := verifyInitData(inArgs, tlwAccess)
	if err != nil {
		return errors.Annotate(err, "Run recovery").Err()
	}
	// Get list of resources will involved in the process
	resourceNames, err := tlwAccess.ListResourcesForUnit(ctx, inArgs.Unit)
	if err != nil {
		return errors.Annotate(err, "Run recovery").Err()
	}
	// TODO (otabek@): add implementation to read config from provided path
	config := action_config.Default()
	for _, resourceName := range resourceNames {
		log.Printf("Run recovery %q: started", resourceName)
		dut, err := tlwAccess.GetDut(ctx, resourceName)
		if err != nil {
			return errors.Annotate(err, "Run recovery").Err()
		}
		// TODO (otabek@): Generate list of plans based task name and DUT info.
		plans := []string{action_config.PlanVerifyDUTWithServo}
		for _, planName := range plans {
			plan, err := config.Plan(planName)
			if err != nil {
				return errors.Annotate(err, "Run recovery").Err()
			}
			sd := &strategy.Strategy{
				Plan:      plan,
				Dut:       dut,
				TlwAccess: tlwAccess,
			}
			err = strategy.RunStrategy(ctx, sd)
			if err != nil {
				return errors.Annotate(err, "Run recovery").Err()
			}
		}
	}
	// TODO (otabek@): Add logic to update DUTs info to inventory.
	return nil
}

func verifyInitData(inArgs *InputArgs, tlwAccess tlw.Access) error {
	if inArgs == nil {
		return errors.Reason("Input parameters is not provided").Err()
	}
	if inArgs.Unit == "" {
		return errors.Reason("Unit is not provide in input parameters").Err()
	}
	if inArgs.TaskName == "" {
		return errors.Reason("TaskName is not specified in input parameters").Err()
	}
	if tlwAccess == nil {
		return errors.Reason("TlwAccess point is not provided").Err()
	}
	return nil
}

// TaskType represents name of the task to run on the target unit.
type TaskType string

const (
	TaskTypeVerify TaskType = "verify"
	TaskTypeRepair TaskType = "repair"
	TaskTypeDeploy TaskType = "deploy"
	TaskTypeAudit  TaskType = "audit"
	TaskTypeCustom TaskType = "custom"
)

// InputArgs provide input arguments for recovery process.
type InputArgs struct {
	// Task executed the unit.
	TaskName TaskType
	// Unit represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	Unit string
}
