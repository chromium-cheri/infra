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
func Run(ctx context.Context, in *InputArgs, a tlw.Access) error {
	// Verification of init data.
	err := verifyInitData(in, a)
	if err != nil {
		return errors.Annotate(err, "run recovery").Err()
	}
	// Get list of resources will involved in the process
	resourceNames, err := a.ListResourcesForUnit(ctx, in.Unit)
	if err != nil {
		return errors.Annotate(err, "run recovery").Err()
	}
	// TODO (otabek@): Add implementation to read config from provided path
	config := config.Default()
	for _, resourceName := range resourceNames {
		log.Printf("Run recovery %q: started", resourceName)
		dut, err := a.GetDut(ctx, resourceName)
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
			if err = plan.Run(ctx, p, dut, a); err != nil {
				return errors.Annotate(err, "run recovery").Err()
			}
		}
	}
	// TODO (otabek@): Add logic to update DUTs info to inventory.
	return nil
}

func verifyInitData(in *InputArgs, a tlw.Access) error {
	if in == nil {
		return errors.Reason("verify: input parameters is not provided").Err()
	}
	if in.Unit == "" {
		return errors.Reason("verify: unit is not provide in input parameters").Err()
	}
	if a == nil {
		return errors.Reason("verify: tlw access point is not provided").Err()
	}
	return nil
}

// InputArgs provide input arguments for recovery process.
type InputArgs struct {
	// Unit represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	Unit string
}
