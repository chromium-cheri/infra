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
	actions    map[string]error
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
func (c runCache) close() {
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

// Cache when action passed.
// The cache value will set to nil.
func (c runCache) actionPass(a *Action) {
	if a.AllowCache {
		c.actions[a.Name] = nil
	}
}

// Cache result when action fail.
// The cache value will set an error as failure reason.
func (c runCache) actionFail(a *Action, e error) {
	if a.AllowCache {
		c.actions[a.Name] = e
	}
}

// Get action error per action.
// If action pass error will be nil.
func (c runCache) getActionError(a *Action) (err error, ok bool) {
	err, ok = c.actions[a.Name]
	return
}

func (c runCache) resetForAction(a *Action) {
	log.Printf("Reset cache for action %q", a.Name)
	delete(c.actions, a.Name)
	for _, dep := range a.Dependencies {
		c.resetForAction(dep)
	}
}

// Cache when recovery passed.
// The cache value will set to nil.
func (c runCache) recoveryPass(a *Action, recovery *Action) {
	r, ok := c.recoveries[a.Name]
	if !ok {
		r = make(map[string]error)
		c.recoveries[a.Name] = r
	}
	r[recovery.Name] = nil
}

// Cache result when recovery fail.
// The cache value will set an error as failure reason.
func (c runCache) recoveryFail(a *Action, recovery *Action, e error) {
	r, ok := c.recoveries[a.Name]
	if !ok {
		r = make(map[string]error)
		c.recoveries[a.Name] = r
	}
	r[recovery.Name] = e
}

// Get action error per recovery.
// If recovery pass error will be nil.
func (c runCache) getRecoveryError(a *Action, recovery *Action) (err error, ok bool) {
	if r, has := c.recoveries[a.Name]; has {
		err, ok = r[recovery.Name]
		return
	}
	return nil, false
}
