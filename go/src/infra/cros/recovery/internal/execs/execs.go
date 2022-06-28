// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package execs provides collection of execution functions for actions and ability to execute them.
package execs

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/debughook"
	"infra/cros/recovery/logger"
	"infra/cros/recovery/logger/metrics"
	"infra/cros/recovery/tlw"
)

// ExecFunction represents an execution function of the action.
// The single exec can be associated with one or more actions.
type ExecFunction func(ctx context.Context, i *ExecInfo) error

var (
	// Map of known exec functions used by recovery engine.
	// Use Register() function to add to this map.
	knownExecMap = make(map[string]ExecFunction)
)

// Register registers new exec function to be used with recovery engine.
// We panic if a name is reused.
func Register(name string, f ExecFunction) {
	if _, ok := knownExecMap[name]; ok {
		panic(fmt.Sprintf("Register exec %q: already registered", name))
	}
	if f == nil {
		panic(fmt.Sprintf("register exec %q: exec function is not provided", name))
	}
	knownExecMap[name] = f
}

// RunArgs holds plan input arguments.
//
// Keep this type up to date with recovery.go:RunArgs .
// Also update recovery.go:runDUTPlans .
type RunArgs struct {
	// Resource name targeted by plan.
	ResourceName string
	DUT          *tlw.Dut
	Access       tlw.Access
	// Logger prints message to the logs.
	Logger logger.Logger
	// Provide option to stop use steps.
	ShowSteps bool
	// Metrics records actions and observations.
	Metrics metrics.Metrics
	// EnableRecovery tells if recovery actions are enabled.
	EnableRecovery bool
	// SwarmingTaskID is the ID of the swarming task we're running under.
	SwarmingTaskID string
	// BuildbucketID is the ID of the buildbucket build we're running under.
	BuildbucketID string
	// LogRoot is an absolute path to a directory that contains logs.
	LogRoot string
	// DebugHook is a user-defined function that makes a decision about whether to run
	// an action or not. It is intended to be used for debugging.
	DebugHook debughook.DebugHook
}

// Get the debug hook in a nil-safe way.
func (ra *RunArgs) GetDebugHook() debughook.DebugHook {
	if ra == nil {
		return nil
	}
	return ra.DebugHook
}

// ExecInfo holds all data required to run exec.
// The struct created every time new for each exec run.
type ExecInfo struct {
	RunArgs *RunArgs
	// Name of exec.
	Name string
	// Extra arguments specified per action for exec.
	ActionArgs []string
	// Timeout specified per action.
	ActionTimeout time.Duration
}

// GetRunArgs in a nil-safe way.
func (ei *ExecInfo) GetRunArgs() *RunArgs {
	if ei == nil {
		return nil
	}
	return ei.RunArgs
}

// GetActiveResource returns what is active resource.
func (ei *ExecInfo) GetActiveResource() string {
	if ei == nil || ei.RunArgs == nil {
		return ""
	}
	return ei.RunArgs.ResourceName
}

// GetAndroid returns Android device from DUT.
func (ei *ExecInfo) GetAndroid() *tlw.Android {
	if ei == nil || ei.RunArgs == nil || ei.RunArgs.DUT == nil {
		return nil
	}
	return ei.RunArgs.DUT.GetAndroid()
}

// GetChromeos returns ChromeOS device from DUT.
func (ei *ExecInfo) GetChromeos() *tlw.ChromeOS {
	if ei == nil || ei.RunArgs == nil || ei.RunArgs.DUT == nil {
		return nil
	}
	return ei.RunArgs.DUT.GetChromeos()
}

// Run runs exec function provided by this package by name.
func Run(ctx context.Context, ei *ExecInfo) error {
	// Get the debug hook. Invoke it and see what the user wants to do.
	decision, bErr := debughook.SafeBefore(ctx, ei.GetRunArgs().GetDebugHook())
	if bErr != nil {
		return errors.Annotate(bErr, "run: during before hook").Err()
	}
	switch decision {
		case "":
			// Do nothing.
		case "good":
			return nil
		case "bad":
			return errors.Reason("failure from debug hook").Err()
		default:
			panic(fmt.Errorf("bad command %q", decision))
	}

	e, ok := knownExecMap[ei.Name]
	if !ok {
		return errors.Reason("exec %q: not found", ei.Name).Err()
	}
	// We're going to retun the eErr, but first we need to invoke the afterHook if it exists.
	eErr := e(ctx, ei)

	// Get the debug hook. Invoke it and see what the user wants to do after the main
	// action has run.
	//
	// We need to take this action immediately after running the exec, but before we return.
	// We don't execute this action inside a defer block because that would complicate the code
	// and running a user-defined after-hook when the user has skipped the action via a before-hook
	// does not make a lot of sense.
	decision, aErr := debughook.SafeAfter(ctx, ei.GetRunArgs().GetDebugHook())
	if aErr != nil {
		return errors.Annotate(aErr, "run: during after hook").Err()
	}
	switch decision {
		case "":
			// Do nothing.
		case "good":
			return nil
		case "bad":
			return errors.Reason("failure from debug hook").Err()
		default:
			panic(fmt.Errorf("bad command %q", decision))
	}
	return eErr
}

// Exist check if exec function with name is present.
func Exist(name string) bool {
	_, ok := knownExecMap[name]
	return ok
}
