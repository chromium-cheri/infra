// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package recovery provides ability to run recovery tasks against on the target units.
package recovery

import (
	"context"
	"log"

	"infra/cros/recovery/internal/tlw"
)

// NewRecovery init process for Recovery instance.
// This is a temporary implementation.
func RunRecovery(ctx context.Context, inArgs *InputArgs, tlwAccess tlw.Access) error {
	log.Printf("Running recovery process")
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
