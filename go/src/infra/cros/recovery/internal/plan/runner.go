// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"context"
	"fmt"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/action"
	"infra/cros/recovery/internal/action/execs"
	"infra/cros/recovery/tlw"
)

// runner holds data to execute the plan.
type runner struct {
	plan   *Plan
	dut    *tlw.Dut
	access tlw.Access
	// Cache of the result of actions.
	actionsCache map[string]*execs.Result
}

// Run executes provided plan.
func Run(ctx context.Context, p *Plan, d *tlw.Dut, a tlw.Access) error {
	r := &runner{
		dut:    d,
		plan:   p,
		access: a,
	}
	return r.run(ctx)
}

// run executes plan actions.
func (r *runner) run(ctx context.Context) error {
	log.Printf("Run plan %q: started\n", r.plan.Name)
	startOver := true // The false if all checks passed
	for startOver {
		// Reset the cache every time when start from beginning
		r.resetCache()
		// Reset flag to avoid infinity loop
		startOver = false
		for _, actionName := range r.plan.Verifiers {
			// Check if action passed/failed
			// During the run we try to fix it by running recovery actions
			res := r.runAction(ctx, actionName)
			if res.Status != execs.StatusPass {
				// If action fails and the recovery actions did not help then we can stop as we cannot pass checks.
				return errors.Reason("run plan %q: action %q fail.", r.plan.Name, actionName).Err()
			}
			// TODO (otabek@) Add logic to mark if recovery used as part of action
		}
	}
	r.resetCache()
	log.Printf("Run plan %q: finished successful\n", r.plan.Name)
	return nil
}

// runAction recursive execute action chains.
// Steps:
// 1) Check cached result.
// 2) Find action config.
// 3) Ensure dependencies.
// 4) Run action and provide result.
func (r *runner) runAction(ctx context.Context, actionName string) *execs.Result {
	log.Printf("Run action %q: started\n", actionName)
	if res, ok := r.actionsCache[actionName]; ok {
		log.Printf("Run action %q: finished with result %q from cache\n", actionName, res.Status)
		return res
	}
	// Find action from plan
	a, err := r.plan.FindAction(actionName)
	if err != nil {
		return &execs.Result{
			Status:      execs.StatusFail,
			Explanation: err.Error(),
		}
	}
	if res := r.runDependencies(ctx, a); res != nil {
		return res
	}
	res := a.RunExec(ctx, r.dut, r.access)
	r.actionsCache[actionName] = res
	log.Printf("Run action %q: finished with state %q\n", actionName, res.Status)
	if res.Explanation != "" {
		log.Printf("Run action %q: finished with explanation %q\n", actionName, res.Explanation)
	}
	return res
}

// runActionDependencies run action dependencies.
// Return result if any fail and nil if all passed.
func (r *runner) runDependencies(ctx context.Context, a *action.Action) *execs.Result {
	if a != nil && len(a.Dependencies) > 0 {
		log.Printf("Run action dependencies of %q\n", a.Name)
		for _, dep := range a.Dependencies {
			res := r.runAction(ctx, dep)
			r.actionsCache[dep] = res
			// If any dependency failed then the acton is counted as failed.
			if res.Status == execs.StatusFail {
				return &execs.Result{
					Status:      execs.StatusFail,
					Skipped:     res.Skipped,
					Explanation: fmt.Sprintf("Fail dependency %q: %s", dep, res.Explanation),
				}
			}
		}
	}
	return nil
}

// resetCache resets all results of actions.
func (r *runner) resetCache() {
	r.actionsCache = make(map[string]*execs.Result)
}
