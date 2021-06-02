// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package strategy

import (
	"context"
	"fmt"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/action"
	"infra/cros/recovery/internal/action/config"
	"infra/cros/recovery/internal/tlw"
)

// Strategy holds strategy data to execute all actions against target resources.
type Strategy struct {
	Dut       *tlw.Dut
	TlwAccess tlw.Access
	Plan      *config.Plan
	// Cache of the result of actions.
	actionsCache map[string]*action.Result
}

// RunStrategy executes provided plan
func RunStrategy(ctx context.Context, s *Strategy) error {
	err := s.internalRun(ctx)
	return errors.Annotate(err, "Run strategy").Err()
}

func (s *Strategy) internalRun(ctx context.Context) error {
	log.Printf("Run strategy plan %q: started\n", s.Plan.Name)
	// Example how the process with execution of strategy.
	startOver := true // false if all checks passed
	for startOver {
		// Clear cache every time when we start from beginning
		s.clearCache()
		// Reset flag to avoid infinity loop
		startOver = false
		for _, actionName := range s.Plan.Verifiers {
			// Check if action passed/failed
			// During the run we try to fix it by running recovery actions
			r := s.runAction(ctx, actionName)
			if r.Status != action.StatusPass {
				// if action fails and the recovery actions did not help then we can stop as we cannot pass checks.
				return errors.Reason("Run strategy verifier %q: action fail.", actionName).Err()
			}
			// if during running the action ‘a’ we used any recovery action then we need to be sure that other action is still valid.
			if r.NextActionUsed {
				startOver = true //set flag to stay in the loop
				// break the look to clean the cache and start over.
				break
			}
		}
	}
	log.Printf("Run strategy plan %q: finished successful\n", s.Plan.Name)
	return nil
}

// runAction recursive execute action chains.
func (s *Strategy) runAction(ctx context.Context, actionName string) *action.Result {
	log.Printf("Run action %q: started\n", actionName)
	if r, ok := s.actionsCache[actionName]; ok {
		return r
	}
	a, err := s.Plan.Action(actionName)
	if err != nil {
		return &action.Result{
			Status:      action.StatusFail,
			Explanation: err.Error(),
		}
	}
	for _, dep := range a.Dependencies {
		log.Printf("Run action dependency %q: started\n", dep)
		// check if we already run it
		r, ok := s.actionsCache[dep]
		if !ok {
			r = s.runAction(ctx, dep)
			s.actionsCache[dep] = r
		}
		// If any dependency failed then the acton is counted as failed.
		if r.Status == action.StatusFail {
			return &action.Result{
				Status:      action.StatusFail,
				Skipped:     r.Skipped,
				Explanation: fmt.Sprintf("Fail dependency %q: %s", dep, r.Explanation),
			}
		}
	}
	execName := a.ExecName
	if execName == "" {
		execName = a.Name
	}
	in := &action.Input{
		Dut:       s.Dut,
		TlwAccess: s.TlwAccess,
	}
	r := action.RunExec(ctx, execName, in)
	log.Printf("Run action %q: finished with state %q\n", actionName, r.Status)
	return r
}

// clearCache reset all results of actions.
func (s *Strategy) clearCache() {
	s.actionsCache = make(map[string]*action.Result)
}
