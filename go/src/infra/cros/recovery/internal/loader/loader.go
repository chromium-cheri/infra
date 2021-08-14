// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package loader provides functionality to load configuration and verify it.
package loader

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/planpb"
)

// TODO(otabek@): Add data validation for loaded config.
// 1) Looping actions

// LoadConfiguration performs loading the configuration source with data validation.
func LoadConfiguration(ctx context.Context, r io.Reader) (*planpb.Configuration, error) {
	log.Debug(ctx, "Load configuration: started.")
	if r == nil {
		return nil, errors.Reason("load configuration: reader is not provided").Err()
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}
	if len(data) == 0 {
		return nil, errors.Reason("load configuration: configuration is empty").Err()
	}
	config := planpb.Configuration{}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, errors.Annotate(err, "load configuration").Err()
	}

	for pName, p := range config.GetPlans() {
		createMissingActions(p, p.GetCriticalActions())
		for _, a := range p.GetActions() {

			createMissingActions(p, a.GetConditions())
			createMissingActions(p, a.GetDependencies())
			createMissingActions(p, a.GetRecoveryActions())
		}
		if err := setAndVerifyExecs(p); err != nil {
			return nil, errors.Annotate(err, "load configuration").Err()
		}

		// check for cycle in dependency
		if err := checkCycle(p); err != nil {
			return nil, errors.Annotate(err, "load configuration: of %s", pName).Err()
		}

	}

	log.Debug(ctx, "Load configuration: finished successfully.")
	return &config, nil
}

// Check whether there exists a cycle of dependencies; raise error when found cycle
func checkCycle(plan *planpb.Plan) error {
	set := map[string]bool{}

	var makrUsage func(string) error

	// dpType stands for each action's type of dependency list
	// dpType can be either one of the three: condition, dependency, recovery
	checkFrom := func(dpType string, currentSetOfActions []string) error {
		for _, actionName := range currentSetOfActions {
			if _, ok := plan.Actions[actionName]; ok {
				if err := makrUsage(actionName); err != nil {
					return errors.Annotate(err, "check %q from %s", actionName, dpType).Err()
				}
			}
		}
		return nil
	}

	makrUsage = func(eachActionName string) error {

		if set[eachActionName] {
			fmt.Println("Error: Loop existed")
			return errors.Reason("found loop").Err()
		}
		set[eachActionName] = true

		if err := checkFrom("condition", plan.Actions[eachActionName].GetConditions()); err != nil {
			return err
		}
		if err := checkFrom("dependency", plan.Actions[eachActionName].GetDependencies()); err != nil {
			return err
		}
		if err := checkFrom("recovery", plan.Actions[eachActionName].GetRecoveryActions()); err != nil {
			return err
		}

		set[eachActionName] = false

		return nil
	}
	for eachActionName := range plan.Actions {
		if _, ok := set[eachActionName]; !ok {
			return makrUsage(eachActionName)
		}
	}
	return nil
}

// createMissingActions creates missing actions to the plan.
func createMissingActions(p *planpb.Plan, actions []string) {
	for _, a := range actions {
		if _, ok := p.GetActions()[a]; !ok {
			p.GetActions()[a] = &planpb.Action{}
		}
	}
}

// execsExist is link to the function to check if exec function is present.
// Link created to create ability to override for local testing.
var execsExist = execs.Exist

// setAndVerifyExecs sets exec-name if missing and validate whether exec is present
// in recovery-lib.
func setAndVerifyExecs(p *planpb.Plan) error {
	for an, a := range p.GetActions() {
		if a.GetExecName() == "" {
			a.ExecName = an
		}
		if !execsExist(a.GetExecName()) {
			return errors.Reason("exec %q is not exist", a.GetExecName()).Err()
		}
	}
	return nil
}
