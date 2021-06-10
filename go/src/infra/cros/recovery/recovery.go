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
	"infra/cros/recovery/internal/plan"
	"infra/cros/recovery/tlw"
)

// Run runs the recovery tasks against the provide unit.
// Process includes:
//   - Verification of input data.
//   - Collect DUTs info.
//   - Load execution plan for required task with verification.
// 	 - Send DUTs info to inventory.
func Run(ctx context.Context, in *InputArgs) error {
	if err := verifyInput(in); err != nil {
		return errors.Annotate(err, "run recovery").Err()
	}
	// Get list of resources will involved in the process
	resourceNames, err := in.Access.ListResourcesForUnit(ctx, in.Unit)
	if err != nil {
		return errors.Annotate(err, "run recovery").Err()
	}
	// TODO (otabek@): Add implementation to read config from provided path
	config := config.Default()
	for _, resourceName := range resourceNames {
		log.Printf("Run recovery %q: started", resourceName)
		dut, err := in.Access.GetDut(ctx, resourceName)
		if err != nil {
			return errors.Annotate(err, "run recovery").Err()
		}
		// TODO (otabek@): Generate list of plans based task name and DUT info.
		plans := []string{plan.PlanVerifyDUTWithServo}
		for _, planName := range plans {
			p, err := config.FindPlan(planName)
			if err != nil {
				return errors.Annotate(err, "run recovery").Err()
			}
			if err = p.Run(ctx, dut, in.Access); err != nil {
				return errors.Annotate(err, "run recovery").Err()
			}
		}
	}
	// TODO (otabek@): Add logic to update DUTs info to inventory.
	return nil
}

// InputArgs provide input arguments for recovery process.
// All input data for the process will be provided by this struct.
type InputArgs struct {
	Access tlw.Access
	// Unit represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	Unit string
}

func verifyInput(in *InputArgs) error {
	if in == nil {
		return errors.Reason("verify: input parameters is not provided").Err()
	}
	if in.Unit == "" {
		return errors.Reason("verify: unit is not provide in input parameters").Err()
	}
	if in.Access == nil {
		return errors.Reason("verify: tlw access point is not provided").Err()
	}
	return nil
}
