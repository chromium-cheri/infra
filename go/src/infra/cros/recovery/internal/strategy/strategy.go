// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package strategy

import (
	"context"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/action"
	"infra/cros/recovery/internal/action/config"
	"infra/cros/recovery/internal/tlw"
)

type Plan string

const (
	PlanServo              Plan = "plan_servo"
	PlanCrosDut            Plan = "plan_cros_dut"
	PlanCrosDutWithServo   Plan = "plan_cros_dut_with_servo"
	PlanJetstreamWithServo Plan = "plan_jetstream_dut_with_servo"
)

// Strategy presents the core or recovery flow which execute all action to verify/recover target resources.
type Strategy struct {
	Plan         Plan
	ResourceName string
	Dut          *tlw.Dut
	TlwAccess    tlw.Access
	Config       *config.Config
	// Cache of the result of actions.
	actionsCache map[string]*action.Result
}

func RunStrategy(ctx context.Context, s *Strategy) error {
	log.Printf("At strategy")
	s.clearCache()
	for _, planName := range s.plansPerInput() {
		log.Printf("Strategy run plan: %s", planName)
		err := s.runPlan(ctx, planName)
		if err != nil {
			return errors.Annotate(err, "run strategy plan").Err()
		}
	}
	return nil
}

func (s *Strategy) plansPerInput() []Plan {
	// TODO (otabek): add logic to detectmine the plans based on DUT info.
	return []Plan{
		PlanCrosDutWithServo,
	}
}

func (s *Strategy) runPlan(ctx context.Context, planName Plan) error {
	log.Printf("Starting execution of plan: %s", planName)
	plan, err := s.Config.Plan(string(planName))
	if err != nil {
		return errors.Annotate(err, "load plan").Err()
	}
	// Example how the process will run
	startOver := true // false if all checks passed
	for startOver {
		s.clearCache()    //clear cache every time when we start from beginning
		startOver = false //reset flag to avoid any issues
		for _, actionName := range plan.Verifiers {
			// check if action passed/failed
			// During the run we try to fix it by running recovery actions
			r := s.runAction(ctx, plan, actionName)
			if r.Status == action.Status_FAIL {
				log.Printf(r.Description)
				// if action fails and the recovery actions did not help then we can stop as we cannot pass checks.
				return errors.Reason("The required action %s fail.", actionName).Err()
			}
			// if during running the action ‘a’ we used any recovery action then we need to be sure that other action is still valid.
			if r.UsedNextActions {
				startOver = true //set flag to stay in the loop
				// break the look to clean the cache and start over.
				break
			}
		}
	}
	log.Printf("Strategy plan: %s finished successful", planName)
	return nil
}

func (s *Strategy) clearCache() {
	s.actionsCache = make(map[string]*action.Result)
}

func (s *Strategy) runAction(ctx context.Context, plan *config.Plan, actionName string) *action.Result {
	log.Printf("Start: %s action", actionName)
	if r, ok := s.actionsCache[actionName]; ok {
		return r
	}
	a, err := plan.Action(actionName)
	if err != nil {
		return actionFailResult(err, false)
	}
	log.Printf("Verify dependencies to action: %s", actionName)
	for _, dep := range a.Dependencies {
		// check if we already run it
		r, ok := s.actionsCache[dep]
		if !ok {
			r = s.runAction(ctx, plan, dep)
			s.actionsCache[dep] = r
		}
		if r.Status == action.Status_FAIL {
			return actionFailDependency(dep, false)
		}
	}
	log.Printf("Starting action: %s", actionName)
	execName := a.ExecName
	if execName == "" {
		execName = a.Name
	}
	in := &action.Input{
		Dut:       s.Dut,
		TlwAccess: s.TlwAccess,
	}
	r, err := action.Run(ctx, execName, in)
	if err != nil {
		return actionFailResult(errors.Annotate(err, "run action: %s", actionName).Err(), false)
	}
	if r.Status == action.Status_PASS {
		log.Printf("End: %s finished with success", actionName)
	}
	return r
}

func actionFailResult(err error, usedNextActions bool) *action.Result {
	return &action.Result{
		Status:          action.Status_FAIL,
		Skipped:         false,
		Description:     err.Error(),
		UsedNextActions: usedNextActions,
	}
}
func actionFailDependency(dependencyName string, usedNextActions bool) *action.Result {
	return &action.Result{
		Status:          action.Status_FAIL,
		Skipped:         false,
		Description:     "Fail dependency: " + dependencyName,
		UsedNextActions: usedNextActions,
	}
}
