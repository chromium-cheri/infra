// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

import (
	"log"
)

// runCache holds run results per actions.
// The structure will holds caches for actions.
type runCache struct {
	actions map[string]error
	// Tracking usage of recoveries under each action.
	recoveries map[string]map[string]error
}

// newRunCache creates new runCache.
func newRunCache() *runCache {
	return &runCache{
		actions:    make(map[string]error),
		recoveries: make(map[string]map[string]error),
	}
}

// clear clears the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c *runCache) close() {
	for k := range c.actions {
		delete(c.actions, k)
	}
	for k := range c.recoveries {
		if m, ok := c.recoveries[k]; ok {
			for rk := range m {
				delete(m, rk)
			}
		}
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

// Reset action and it's dependencies results from cache.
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
	rm, ok := c.recoveries[a.Name]
	if !ok {
		rm = make(map[string]error)
		c.recoveries[a.Name] = rm
	}
	rm[r.Name] = e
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
	if rm, has := c.recoveries[a.Name]; has {
		_, ok := rm[r.Name]
		return ok
	}
	return false
}
