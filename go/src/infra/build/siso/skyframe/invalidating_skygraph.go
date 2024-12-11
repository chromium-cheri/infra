// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type InvalidatingSkyGraph struct {
	graph *SkyGraph
}

// Unlock makes the graph available for either future calculations or future invalidates.
func (g *InvalidatingSkyGraph) Unlock() {
	g.graph.modeMutex.Unlock()
}

// markMaybeStale marks a function as potentially stale. This will force the
// dependencies to evaluate, and then only rerun it if the dependency changed.
func (g *InvalidatingSkyGraph) markMaybeStale(v *SkyNode) {
	v.mutex.Lock()
	// maybeStale is the second-highest, so only fresh can downgrade to maybeStale.
	if v.state == fresh {
		v.state = maybeStale
		v.mutex.Unlock()
		// We don't need a lock to access the dependees.
		v.dependees.Range(func(value any, _ any) bool {
			g.markMaybeStale(value.(*SkyNode))
			return true
		})
	} else {
		v.mutex.Unlock()
	}
}

// MarkStale marks a function as stale. This will force it to re-evaluate the
// next time it, or the transitive dependencies of it, rerun.
func (g *InvalidatingSkyGraph) MarkStale(key SkyKey) {
	if v, ok := g.graph.get(key); ok {
		v.mutex.Lock()
		v.state = stale
		v.dependees.Range(func(value any, _ any) bool {
			g.markMaybeStale(value.(*SkyNode))
			return true
		})
		v.mutex.Unlock()
	}
}
