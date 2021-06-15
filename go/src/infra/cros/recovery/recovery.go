// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package recovery provides ability to run recovery tasks against on the target units.
package recovery

import (
	"context"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/config"
	"infra/cros/recovery/internal/plan/execs"
	"infra/cros/recovery/tlw"
)

// Run runs the recovery tasks against the provide unit.
// Process includes:
//   - Verification of input data.
//   - Collect DUTs info.
//   - Load execution plan for required task with verification.
//   - Send DUTs info to inventory.
func Run(ctx context.Context, in *Input) error {
	if err := in.verify(); err != nil {
		return errors.Annotate(err, "run recovery: verify input").Err()
	}
	// Get list of resources will involved in the process
	resources, err := in.Access.ListResourcesForUnit(ctx, in.UnitName)
	if err != nil {
		return errors.Annotate(err, "run recovery").Err()
	}
	// TODO(otabek@): Add implementation to load config
	c := config.Default()
	for _, resource := range resources {
		log.Printf("Run recovery %q: started", resource)
		dut, err := in.Access.GetDut(ctx, resource)
		if err != nil {
			return errors.Annotate(err, "run recovery %q", resource).Err()
		}
		log.Printf("Run recovery %q: received DUT %q info", resource, dut.Name)
		for _, planName := range dutPlans(dut, in) {
			log.Printf("Run recovery %q: plan %q.", dut.Name, planName)
			p, err := c.FindPlan(planName)
			if err != nil {
				return errors.Annotate(err, "run recovery").Err()
			}
			// Creating one input for all actions inside the plan.
			ei := &execs.Input{
				DUT:    dut,
				Access: in.Access,
			}
			if err = p.Run(ctx, ei); err != nil {
				return errors.Annotate(err, "run recovery").Err()
			}
		}
	}
	// TODO(otabek@): Add logic to update DUTs info to inventory.
	return nil
}

// Input provide input arguments for recovery process.
type Input struct {
	Access tlw.Access
	// UnitName represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	UnitName string
}

func (in *Input) verify() error {
	if in == nil {
		return errors.Reason("input is empty").Err()
	} else if in.UnitName == "" {
		return errors.Reason("unit name is not provided").Err()
	} else if in.Access == nil {
		return errors.Reason("access point is not provided").Err()
	}
	return nil
}

// dutPlans provided list of plans per DUT and input data.
// Choose of plans will be based on:
// 1) SetupType of DUT,
// 2) Present information about peripherals,
// 3) Environment or input options.
func dutPlans(dut *tlw.Dut, in *Input) []string {
	// TODO(otabek@): Add logic to understand tasks and other input params
	if dut.SetupType == tlw.DUTSetupTypeLabstation {
		return []string{
			config.PlanRepairLabstation,
		}
	}
	return []string{
		config.PlanRepairServo,
		config.PlanRepairDUT,
	}
}
