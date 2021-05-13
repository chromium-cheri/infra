// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package recovery provides ability to run recovery tasks against on the target units.
package recovery

import (
	"context"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"

	"infra/cros/recovery/internal/tlw"
)

type Recovery struct {
	in  *InputArgs
	tlw tlw.Access
	// Map of the DUTs present in setup.
	hosts map[string]*tls.Dut
}

func NewRecovery(ctx context.Context, in *InputArgs, tlw tlw.Access) (*Recovery, error) {
	return &Recovery{
		in:  in,
		tlw: tlw,
	}, nil
}

// Read recovery plan with minimal verifier list from API or config file.
// Register all Actions to the Strategy.
// Generate custom Actions by config file if required.
func (r *Recovery) ReadPlan() error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// Run executes recovery process.
func (r *Recovery) Run(ctx context.Context) error {
	return status.Errorf(codes.Unimplemented, "Not implemented")
}

// TaskType represents name of the task to run on the target unit.
type TaskType string

const (
	TaskTypeVerify TaskType = "verify"
	TaskTypeRepair TaskType = "repair"
)

// InputArgs provide input arguments for recovery process.
type InputArgs struct {
	TaskName TaskType
	// Target unit.
	TargetUnit string
}
