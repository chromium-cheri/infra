// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package plan

// status represents result state of runned action.
type status string

const (
	pass status = "pass"
	fail status = "fail"
)

// runCache holds results states per actions during running the plan.
// The structure will holds cache about user recovery actions.
type runCache struct {
	actions    map[string]status
	recoveries map[string]map[string]status
}

// created new cache for plan running.
func newRunCache() *runCache {
	return &runCache{
		actions: make(map[string]status),
	}
}

// clear clears the cache in effective way.
// Please read https://github.com/golang/go/issues/20138 for more details.
func (c runCache) close() {
	for k := range c.actions {
		delete(c.actions, k)
	}
}

// Set cache result status per action.
func (c runCache) setActionStatus(a *Action, s status) {
	c.actions[a.Name] = s
}

// Get cache result status per action.
func (c runCache) getActionStatus(a *Action) (s status, ok bool) {
	s, ok = c.actions[a.Name]
	return
}
