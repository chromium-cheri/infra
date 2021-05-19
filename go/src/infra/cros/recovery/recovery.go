// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package recovery provides ability to run recovery tasks against on the target units.
package recovery

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/common/errors"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"

	"infra/cros/recovery/internal/tlw"
)

// Recovery holds info for recovery tasks which include DUTs info, input parameters.
type Recovery struct {
	in  *InputArgs
	tlw tlw.Access
	// Map of the DUTs present in setup.
	hosts map[string]*tls.Dut
}

// NewRecovery init process for Recovery instance.
// Process includes:
//   - Verification of input data.
//   - Collect DUTs info.
//   - Load execution plan for required task with verification.
func NewRecovery(ctx context.Context, in *InputArgs, tlw tlw.Access) (*Recovery, error) {
	r := &Recovery{
		in:  in,
		tlw: tlw,
	}
	// Steps
	// Verification of input data.
	// Get list of resources will involved in the process
	// Load DUT info for each resource
	// Load execution plan for required task
	if err := r.readPlan(); err != nil {
		return nil, errors.Annotate(err, "Init Recovery").Err()
	}
	// Verify execution plan regarding loops and missed actions.
	return r, nil
}

// Read recovery plan with minimal verifier list from API or config file.
// Register all Actions to the Strategy.
// Generate custom Actions by config file if required.
func (r *Recovery) readPlan() error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Run executes recovery process.
func (r *Recovery) Run(ctx context.Context) error {
	// Run all registered Strategies for each DUT
	return status.Errorf(codes.Unimplemented, "Not implemented")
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
	// Target Unit represents some device setup against which running some tests or task in the system.
	// The unit can be represented as a single DUT or group of the DUTs registered in inventory as single unit.
	Unit string
}
