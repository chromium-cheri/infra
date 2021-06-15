// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"context"

	"infra/cros/recovery/internal/plan/execs"
)

// CacheStrategy specified strategy to keep result in cache.
type CacheStrategy string

const (
	// The result is always cached.
	CacheStrategyAlways = "ALWAYS"
	// The result never cached.
	CacheStrategyNever = "NEVER"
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
	// List of action names used to try recover fail of this action.
	Recoveries []string
	// If true then the action is allowed to fail without affecting the flow.
	CanFail bool
	// Strategy how keep result in the cache.
	// If result is not keeping in the cache it will re-run evrytime when action meet.
	CacheStrategy CacheStrategy
}

// RunExec executes exec by name provide in action.
func (a *Action) RunExec(ctx context.Context, in *execs.Input) error {
	// If ExecName is not specified the will be used Name of action.
	if a.ExecName == "" {
		a.ExecName = a.Name
	}
	return execs.Run(ctx, a.ExecName, in)
}

// allowCache provides answer is cache strategy set to always.
func (a *Action) allowCache() bool {
	if a != nil && a.CacheStrategy == CacheStrategyNever {
		return false
	}
	return true
}
