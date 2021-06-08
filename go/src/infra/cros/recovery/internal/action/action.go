// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and work with actions and execution functions.
package action

import (
	"context"
	"fmt"

	"infra/cros/recovery/internal/action/execs"
	"infra/cros/recovery/tlw"
)

// Action represents a recovery action, which can perform either a verification action or a repair action
type Action struct {
	// Unique human readable short name of the action.
	// Please use names in lowercase and only alphanumeric symbols with underscore.
	// Names must be unique within a plan.
	// Example: dut_ping, dut_ssh, rpm_cycle, servod_echo.
	Name string
	// Code of the execution block. The name of action will be used if not provided.
	ExecName string
	// List of action names which have to pass to start execution of this action.
	Dependencies []string
}

// RunExec executes exec by name provide in action.
func (a *Action) RunExec(ctx context.Context, d *tlw.Dut, access tlw.Access) *execs.Result {
	if a == nil {
		return &execs.Result{
			Status:      execs.StatusFail,
			Explanation: fmt.Sprintf("RunExec: action is not provided"),
		}
	}
	// If ExecName is not specified the will be used Name of action.
	n := a.Name
	if a.ExecName != "" {
		n = a.ExecName
	}
	return execs.Run(ctx, n, &execs.Input{
		DUT:    d,
		Access: access,
	})
}
