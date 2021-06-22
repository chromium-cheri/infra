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
	// If set true then the action result will be cached and used for the next attempt.
	// If set false then action will run every time.
	AllowCache bool
}

// runAction represents recursive executable function to run single action with dependencies and recoveries.
func (a *Action) run(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	if err := a.runDependencies(ctx, c, args); err != nil {
		c.cacheAction(a, err)
		return errors.Annotate(err, "run action %q", a.Name).Err()
	}
	if err := execs.Run(ctx, a.ExecName, args); err != nil {
		if rErr := a.runRecoveries(ctx, c, args); rErr != nil {
			if _, ok := rErr.(*startOverError); ok {
				// Print action error to keep the track of errors.
				log.Printf("Action %q: fail. Error: %s", a.Name, err)
				// Pass over.
				return rErr
			}
			return errors.Annotate(rErr, "run action %q", a.Name).Err()
		}
		// Cache action error only after recoveries.
		c.cacheAction(a, err)
		return errors.Annotate(err, "run action %q", a.Name).Err()
	}
	c.cacheAction(a, nil)
	return nil
}

// runDependencies runs dependencies of the action.
func (a *Action) runDependencies(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	if len(a.Dependencies) > 0 {
		for i, dep := range a.Dependencies {
			log.Printf("Run dependency %q: started.", dep.Name)
			if r, ok := c.getActionError(dep); ok {
				if r == nil {
					log.Printf("Dependency %q: pass (cached).", dep.Name)
					continue
				} else if dep.AllowFail {
					log.Printf("Dependency %q: fail (cached). Error: %s", dep.Name, r)
					if i == len(a.Dependencies)-1 {
						log.Printf("Ignore error as dependency %q is allowed to fail.", dep.Name)
					} else {
						log.Printf("Continue to next dependency as %q is allowed to fail.", dep.Name)
					}
					continue
				}
				return errors.Annotate(r, "run dependency %q: fail (cached)", dep.Name).Err()
			}
			if err := dep.run(ctx, c, args); err != nil {
				if dep.AllowFail {
					log.Printf("Dependency %q: fail. Error: %s", dep.Name, err)
					if i == len(a.Dependencies)-1 {
						log.Printf("Ignore error as dependency %q is allowed to fail.", dep.Name)
					} else {
						log.Printf("Continue to next dependency as %q is allowed to fail.", dep.Name)
					}
				} else {
					return errors.Annotate(err, "run dependency %q", dep.Name).Err()
				}
			} else {
				log.Printf("Dependency %q: finished successfully.", dep.Name)
			}
		}
	}
	return nil
}

// runRecoveries runs recoveries of the action.
func (a *Action) runRecoveries(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	if len(a.Recoveries) > 0 {
		log.Printf("Run action %q: started recoveries.", a.Name)
	}
	for _, recovery := range a.Recoveries {
		log.Printf("Run recovery %q: started.", recovery.Name)
		if _, ok := c.getRecoveryError(a, recovery); ok {
			log.Printf("Recovery %q: used (cached).", recovery.Name)
			continue
		}
		if err := recovery.run(ctx, c, args); err != nil {
			c.recoveryFail(a, recovery, err)
			log.Printf("Recovery %q: fail. Error: %s ", recovery.Name, err)
			continue
		}
		c.recoveryPass(a, recovery)
		c.resetForAction(a)
		// Request to start verifiers over.
		return &startOverError{action: recovery}
	}
	if len(a.Recoveries) > 0 {
		log.Printf("Run action %q: No recoveries left to try.", a.Name)
	}
	return nil
}

// print prints the action structure recursively.
func (a *Action) print(prefix string) string {
	ap := fmt.Sprintf("Action %q, Exec: %s, AllowFail: %v, AllowCache: %v", a.Name, a.ExecName, a.AllowFail, a.AllowCache)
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

// startOverError holds data to request start-over verification of the plan.
type startOverError struct {
	// Action requested to start verification over
	action *Action
}

// Error implements error interface for startOverError.
func (e *startOverError) Error() string {
	return fmt.Sprintf("action %q requested to start verifications over", e.action.Name)
}
