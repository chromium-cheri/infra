// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"context"

	"infra/cros/recovery/internal/plan/execs"
)

// Action represents a recovery action, which can perform either a verification action or a repair action.
type Action struct {
	// Unique human readable short name of the action.
	// Please use names in lowercase and only alphanumeric symbols with underscore.
	// Names must be unique within a plan.
	// Example: dut_ping, dut_ssh, rpm_cycle, servod_echo.
	Name string
	// Name of the Exec to use. The name of action will be used if not provided.
	ExecName string
	// List of action names which have to pass to start execution of this action.
	Dependencies []string
	// If set true then the action is allowed to fail without affecting the plan result.
	// If the action has recovery actions they will be tried and if action still fail it will be skipped.
	// The fault will be logged.
	AllowFail bool
}

// RunExec executes exec by name provide in action.
func (a *Action) RunExec(ctx context.Context, args *execs.RunArgs) error {
	// If ExecName is not specified the will be used Name of action.
	if a.ExecName == "" {
		a.ExecName = a.Name
	}
	return execs.Run(ctx, a.ExecName, args)
}
