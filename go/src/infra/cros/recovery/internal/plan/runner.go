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

// run executes plan actions.
func run(ctx context.Context, plan *Plan, in *execs.Input) error {
	c := make(actionCache)
	defer c.clean()
	rc := make(recoveryActionCache)
	defer rc.clean()
	log.Printf("Run plan %q: started", plan.Name)
	var startOver bool
	for {
		for _, actionName := range plan.Verifiers {
			a, err := plan.FindAction(actionName)
			if err != nil {
				c.cache(actionName, fail)
				return errors.Annotate(err, "run plan %q", plan.Name).Err()
			}
			if err := runAction(ctx, a, c, rc, plan, in, 1); err != nil {
				if _, ok := err.(*startOverError); ok {
					// Set request to start-over.
					startOver = true
					break
				}
				if a.CanFail {
					log.Printf("Run plan %q: %s", plan.Name, err)
					log.Printf("Skip as action %q is allowed to fail", a.Name)
					continue
				}
				// if action fails and the recovery actions did not help then we can stop as we cannot pass checks.
				return errors.Annotate(err, "run plan %q", plan.Name).Err()
			}
		}
		if startOver {
			startOver = false
		} else {
			break
		}
	}
	log.Printf("Run plan %q: finished successful", plan.Name)
	return nil
}

// runAction provides recursive executable function to run single and dependend actions.
// Steps:
// 1) Check cached result.
// 2) Run action and cache the result.
// 3) Ensure dependencies.
// 4) Run recoveries. If pass then star-over.
func runAction(ctx context.Context, a *Action, c actionCache, rc recoveryActionCache, p *Plan, in *execs.Input, al int) error {
	// Check cache for previous result.
	if s, ok := c[a.Name]; ok {
		if s == pass {
			log.Printf("run action %q: passed based on cache", a.Name)
			return nil
		}
		return errors.Reason("run action %q: fail based on cache", a.Name).Err()
	}
	if err := runDependencies(ctx, a, c, rc, p, in, al); err != nil {
		return err
	}
	log.Printf("Run action %q: started", a.Name)
	if err := a.RunExec(ctx, in); err != nil {
		if a.allowCache() {
			c.cache(a.Name, fail)
		}
		// Only run recovery for the first level actions.
		if al == 1 && len(a.Recoveries) > 0 {
			log.Printf("run action %q: %s", a.Name, err)
			if err := runRecovery(ctx, a, c, rc, p, in, al); err != nil {
				if _, ok := err.(*startOverError); ok {
					// Passing up without changes.
					return err
				}
				return errors.Annotate(err, "run action %q", a.Name).Err()
			}
		} else {
			return errors.Annotate(err, "run action %q", a.Name).Err()
		}
	}
	if a.allowCache() {
		c.cache(a.Name, pass)
	}
	log.Printf("Run action %q: passed", a.Name)
	return nil
}

// runActionDependencies run action dependencies.
func runDependencies(ctx context.Context, a *Action, c actionCache, rc recoveryActionCache, p *Plan, in *execs.Input, al int) error {
	if len(a.Dependencies) > 0 {
		log.Printf("Run dependencies %q: started", a.Name)
		for _, depName := range a.Dependencies {
			dep, err := p.FindAction(depName)
			if err != nil {
				c.cache(depName, fail)
				return errors.Annotate(err, "run dependency %q", depName).Err()
			}
			if err := runAction(ctx, dep, c, rc, p, in, al+1); err != nil {
				return errors.Annotate(err, "run dependency %q", depName).Err()
			}
		}
		log.Printf("Run dependencies %q: passed", a.Name)
	}
	return nil
}

func runRecovery(ctx context.Context, a *Action, c actionCache, rc recoveryActionCache, p *Plan, in *execs.Input, al int) error {
	if len(a.Recoveries) > 0 {
		log.Printf("run recoveries for action %q: started", a.Name)
	}
	for _, recovery := range a.Recoveries {
		cache, ok := rc[a.Name]
		if !ok {
			cache = make(actionCache)
			rc[a.Name] = cache
		}
		if _, ok := cache[recovery]; ok {
			log.Printf("run recovery %q: already used", recovery)
			continue
		}
		ra, err := p.FindAction(recovery)
		if err != nil {
			c.cache(recovery, fail)
			rc.cache(a.Name, recovery, fail)
			log.Printf("run recovery %q: not found", recovery)
			continue
		}
		if err := runAction(ctx, ra, c, rc, p, in, al+1); err != nil {
			c.cache(recovery, fail)
			rc.cache(a.Name, recovery, fail)
			log.Printf("run recovery %q: %s", recovery, err)
			continue
		}
		// Recovery action finished with success.
		c.cache(recovery, pass)
		rc.cache(a.Name, recovery, pass)
		// Reset cache fro action and dependency before request start-over.
		c.resetActionCache(a, p)
		// Return process to start-over.
		err = &startOverError{actionName: a.Name, recoveryName: recovery}
		log.Printf("run plan %q: %s", p.Name, err)
		return err
	}
	return errors.Reason("run recoveries for action %q: not recovery actions to run", a.Name).Err()
}

// status represents result state of runned action.
type status string

const (
	pass status = "pass"
	fail status = "fail"
)

// actionCache link type represent cache for actions.
type actionCache map[string]status

// cache sets action result to the cache.
func (c actionCache) cache(an string, s status) {
	c[an] = s
}

// resetActionCache resets cache for action and dependencies.
func (c actionCache) resetActionCache(a *Action, p *Plan) {
	log.Printf("Reset cache for %q", a.Name)
	delete(c, a.Name)
	for _, depName := range a.Dependencies {
		dep, err := p.FindAction(depName)
		if err == nil {
			c.resetActionCache(dep, p)
		}
	}
}

// clean cleans the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c actionCache) clean() {
	for k := range c {
		delete(c, k)
	}
}

type recoveryActionCache map[string]actionCache

// clean cleans the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c recoveryActionCache) clean() {
	for k, v := range c {
		v.clean()
		delete(c, k)
	}
}

// cache sets action recovery result to the cache.
func (c recoveryActionCache) cache(an, rn string, s status) {
	rc, ok := c[an]
	if !ok {
		rc = make(actionCache)
		c[an] = rc
	}
	rc[rn] = s
}

// startOverError holds data to request start-over verification of the plan.
type startOverError struct {
	actionName   string
	recoveryName string
}

// Error provides implementation for error interface.
func (e *startOverError) Error() string {
	return fmt.Sprintf("recovery action %q:%q requested start-over verification", e.actionName, e.recoveryName)
}
