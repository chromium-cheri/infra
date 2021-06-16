// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"context"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/plan/execs"
)

// run executes plan actions.
func run(ctx context.Context, plan *Plan, args *execs.RunArgs) error {
	c := make(actionCache)
	defer c.clear()
	log.Printf("Run plan %q: started", plan.Name)
	// TODO(otabek@): Add loop to re run verifiers if any recovery action was used and passed.
	for _, actionName := range plan.Verifiers {
		a, err := plan.FindAction(actionName)
		if err != nil {
			return errors.Annotate(err, "run plan %q", plan.Name).Err()
		}
		if err := runAction(ctx, a, c, plan, args); err != nil {
			if a.AllowFail {
				log.Printf("Run plan %q: action %q: fail. %s", plan.Name, a.Name, err)
				log.Printf("Continue as action %q marked as allow-fail.", a.Name)
			} else {
				return errors.Annotate(err, "run plan %q", plan.Name).Err()
			}
		}
		// TODO(otabek@): Add logic to reset cache if recovery actions used during running.
	}
	log.Printf("Run plan %q: finished successfully", plan.Name)
	return nil
}

// runAction represents recursive executable function to run single action with dependencies and recovery actions.
// Steps:
// 1) Check cached result.
// 2) Ensure dependencies.
// 3) Run action and cache the result.
func runAction(ctx context.Context, a *Action, c actionCache, p *Plan, args *execs.RunArgs) error {
	// Check if there is cached result from previous run.
	if s, ok := c[a.Name]; ok {
		if s == pass {
			log.Printf("Run action %q: cached result is pass", a.Name)
			return nil
		}
		return errors.Reason("run action %q: cached result is fail", a.Name).Err()
	}
	if err := runDependencies(ctx, a, c, p, args); err != nil {
		return err
	}
	log.Printf("Run action %q: started", a.Name)
	// TODO(otabek@): Cache results based on action settings.
	if err := a.RunExec(ctx, args); err != nil {
		c[a.Name] = fail
		return errors.Annotate(err, "run action %q", a.Name).Err()
	}
	log.Printf("Run action %q: passed", a.Name)
	c[a.Name] = pass
	return nil
}

// runActionDependencies runs dependencies of the action.
func runDependencies(ctx context.Context, a *Action, c actionCache, p *Plan, args *execs.RunArgs) error {
	if len(a.Dependencies) > 0 {
		log.Printf("Run dependencies for action %q: started", a.Name)
		for _, depName := range a.Dependencies {
			dep, err := p.FindAction(depName)
			if err != nil {
				return errors.Annotate(err, "run dependency %q", depName).Err()
			}
			if err := runAction(ctx, dep, c, p, args); err != nil {
				return errors.Annotate(err, "run dependency %q", depName).Err()
			}
		}
		log.Printf("Run dependencies for action %q: passed", a.Name)
	}
	return nil
}

// status represents result state of runned action.
type status string

const (
	pass status = "pass"
	fail status = "fail"
)

// actionCache keeps results of actions runner per plan.
type actionCache map[string]status

// clear clears the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c actionCache) clear() {
	for k := range c {
		delete(c, k)
	}
}
