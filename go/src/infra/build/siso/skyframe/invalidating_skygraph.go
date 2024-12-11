// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

// InvalidatingSkyGraph is a graph that can invalidate nodes.
// Unlock it when you're done.
type InvalidatingSkyGraph struct {
	graph *SkyGraph
}

// Unlock makes the graph available for either future calculations or future invalidates.
func (g *InvalidatingSkyGraph) Unlock() {
	g.graph.modeMutex.Unlock()
}

// markMaybeStale marks a function as potentially stale. This will force the
// dependencies to evaluate, and then only rerun it if the dependency changed.
func (n *skyNode) markMaybeStale() {
	n.mutex.Lock()
	// maybeStale is the second-freshest, so only fresh can downgrade to maybeStale.
	if n.state == fresh {
		n.state = maybeStale
		n.mutex.Unlock()
		// We don't need a lock to access the dependees since it's of type sync.Map.
		n.dependees.Range(func(value any, _ any) bool {
			value.(*skyNode).markMaybeStale()
			return true
		})
	} else {
		n.mutex.Unlock()
	}
}

// MarkStale marks a function call as stale. This will force it to re-evaluate the
// next time it, or the transitive dependencies of it, rerun.
func (g *InvalidatingSkyGraph) MarkStale(key skyKey) {
	if v, ok := g.graph.get(key); ok {
		v.mutex.Lock()
		v.state = stale
		v.dependees.Range(func(value any, _ any) bool {
			value.(*skyNode).markMaybeStale()
			return true
		})
		v.mutex.Unlock()
	}
}
