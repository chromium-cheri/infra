// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"context"
	"fmt"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/plan/execs"
)

// Action represents a recovery action, which can perform either a verification action or a repair action.
type Action struct {
	// Unique human readable short name of the action.
	// Please use names in lowercase and only alphanumeric symbols with underscore.
	// Names must be unique within a plan.
	// Example: dut_ping, dut_ssh, rpm_cycle, servod_echo.
	Name string
	// Name of the Exec function to use.
	// The name of action will be used if not provided.
	ExecName string
	// List of actions has to pass to allow start execution of this action.
	Dependencies []*Action
	// List of actions used to recover this action if it is fail.
	Recoveries []*Action
	// If set true then the action is allowed to fail without affecting the plan result.
	// If the action has recovery actions they will be tried and if action still fail it will be skipped.
	AllowFail bool
}

// runAction represents recursive executable function to run single action with dependencies and recovery actions.
// Steps:
// 1) Check cached result.
// 2) Ensure dependencies.
// 3) Run action and cache the result.
func (a *Action) run(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	// Check if there is cached result from previous run.
	if s, ok := c.getActionStatus(a); ok {
		if s == pass {
			log.Printf("Run action %q: cached result is pass", a.Name)
			return nil
		}
		return errors.Reason("run action %q: cached result is fail", a.Name).Err()
	}
	if err := a.runDependencies(ctx, c, args); err != nil {
		return errors.Annotate(err, "run action %q", a.Name).Err()
	}
	log.Printf("Run action %q: started", a.Name)
	// TODO(otabek@): Cache results based on action settings.
	if err := execs.Run(ctx, a.ExecName, args); err != nil {
		if a.AllowFail {
			log.Printf("Run action %q: fail. Skipping as allowed to fail. error: %s", a.Name, err)
		} else {
			c.setActionStatus(a, fail)
			return errors.Annotate(err, "run action %q", a.Name).Err()
		}
	} else {
		log.Printf("Run action %q: passed", a.Name)
	}
	c.setActionStatus(a, pass)
	return nil
}

// runActionDependencies runs dependencies of the action.
func (a *Action) runDependencies(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	if len(a.Dependencies) > 0 {
		log.Printf("Run dependencies for action %q: started", a.Name)
		for _, dep := range a.Dependencies {
			if err := dep.run(ctx, c, args); err != nil {
				return errors.Annotate(err, "run dependency %q", dep.Name).Err()
			}
		}
		log.Printf("Run dependencies for action %q: passed", a.Name)
	}
	return nil
}

// print prints the action structure recursively.
func (a *Action) print(prefix string) string {
	ap := fmt.Sprintf("Action %q, Exec: %s, AllowFail: %v,", a.Name, a.ExecName, a.AllowFail)
	if len(a.Dependencies) > 0 {
		ap += fmt.Sprintf("%sDependencies:", prefix)
		for i, d := range a.Dependencies {
			ap += fmt.Sprintf("%s%d: %s", prefix, i, d.print(prefix+"  "))
		}
	}
	if len(a.Recoveries) > 0 {
		ap += fmt.Sprintf("%sRecoveries:", prefix)
		for i, r := range a.Recoveries {
			ap += fmt.Sprintf("%s%d: %s", prefix, i, r.print(prefix+"  "))
		}
	}
	return ap
}
