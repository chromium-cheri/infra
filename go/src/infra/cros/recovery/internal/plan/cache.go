// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"fmt"
	"log"
)

// runCache holds cache per actions for running plan.
// The structure will holds caches for running plan with actions.
type runCache struct {
	// actions associates action names to errors.
	// An action that failed is associated with a non-nil error.
	// An action that succeeded is associated with nil.
	actions map[string]error
	// Tracking usage of recoveries under each action.
	// Key represents two names "action_name|recovery_name".
	// An recovery that failed is associated with a non-nil error.
	// An recovery that succeeded is associated with nil.
	// The goal of cache it to track usage to prevent looping recovery-verify
	// for cases when recovery is not cashable.
	recoveries map[string]error
}

// newRunCache creates new runCache.
func newRunCache() *runCache {
	return &runCache{
		actions:    make(map[string]error),
		recoveries: make(map[string]error),
	}
}

// close clears the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c *runCache) close() {
	for k := range c.actions {
		delete(c.actions, k)
	}
	for k := range c.recoveries {
		delete(c.recoveries, k)
	}
}

// Cache result when action fail.
// The cache value will set an error as failure reason.
func (c *runCache) cacheAction(a *Action, e error) {
	if a.AllowCache {
		c.actions[a.Name] = e
	}
}

// Get action error per action.
// If action pass error will be nil.
func (c *runCache) getActionError(a *Action) (err error, ok bool) {
	err, ok = c.actions[a.Name]
	return
}

// Reset action and its dependencies results from cache.
func (c *runCache) resetForAction(a *Action) {
	log.Printf("Reset cache for action %q", a.Name)
	delete(c.actions, a.Name)
	for _, dep := range a.Dependencies {
		c.resetForAction(dep)
	}
}

// Cache result when recovery action used.
// The cache value will set an error as failure reason.
func (c *runCache) cacheRecovery(a *Action, r *Action, e error) {
	c.recoveries[c.createRecoveryKey(a, r)] = e
	// Caching in case recovery used for another action.
	c.cacheAction(r, e)
}

// Check if recovery action was used for the action.
func (c *runCache) isRecoveryUsed(a *Action, r *Action) bool {
	// If used at all.
	if _, ok := c.getActionError(r); ok {
		return ok
	}
	// If recovery is not cashable check if used for this action.
	_, ok := c.recoveries[c.createRecoveryKey(a, r)]
	return ok
}

// createRecoveryKey creates key for recoveries map.
// The key contains two actions names.
// Example: 'action1|action2'.
func (c *runCache) createRecoveryKey(a *Action, r *Action) string {
	return fmt.Sprintf("%s|%s", a.Name, r.Name)
}
