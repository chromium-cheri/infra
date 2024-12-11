// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

type InvalidatingSkyGraph struct {
	graph *SkyGraph
}

func (g *SkyGraph) Invalidating() InvalidatingSkyGraph {
	g.modeMutex.Lock()
	return InvalidatingSkyGraph{graph: g}
}

func (g *InvalidatingSkyGraph) Unlock() {
	g.graph.modeMutex.Unlock()
}

func (g *InvalidatingSkyGraph) markMaybeStale(key SkyKey) {
	if v, ok := g.graph.getNode(key); ok {
		v.mutex.Lock()
		if v.state == fresh {
			v.state = maybeStale
			v.mutex.Unlock()
			// We don't need a lock to access the children.
			// The children can't change since we're in invalidate mode.
			v.dependees.Range(func(key any, _ any) bool {
				g.markMaybeStale(key.(SkyKey))
				return true
			})

		} else {
			v.mutex.Unlock()
		}
	}
}

func (g *InvalidatingSkyGraph) MarkStale(key SkyKey) {
	if v, ok := g.graph.getNode(key); ok {
		v.mutex.Lock()
		v.state = stale
		v.dependees.Range(func(key any, _ any) bool {
			g.markMaybeStale(key.(SkyKey))
			return true
		})
		v.mutex.Unlock()
	}
}
