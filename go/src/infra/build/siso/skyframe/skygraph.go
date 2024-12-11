// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

// The package skyframe contains a graph of pure functions. It is based on bazel's SkyFrame.
// The main source of confusion for anyone familiar with SkyFrame is that here, an instance of the SkyKey type is equivalent to bazel's SkyKey, while the type itself corresponds to bazel's SkyFunction.

// Using SkyFunctions:
// skyGraph.Execute(ConfiguredBuildTargetKey{label: "//foo/bar"})
//   returns ConfiguredBuildTarget{...}}
// ch1 := skyGraph.ExecuteAsync(ConfiguredBuildTargetKey{label: "//foo/bar"})
// ch2 := skyGraph.ExecuteAsync(ConfiguredBuildTargetKey{label: "//baz"})
// target1 := <-ch1
// target2 := <-ch2
//   This allows you to execute SkyFunctions in parallel easily.
//

// Writing SkyFunctions:
// type ConfiguredBuildTargetKey struct {
//   label string
// }
// func (k ConfiguredBuildTargetKey) Execute(dc *DepCollector) SkyValue {
//   targetCh := dc.ExecuteAsync(BuildTargetKey{})
//   configCh := dc.ExecuteAsync(CurrentConfigKey{})
//   target := Cast[*BuildTarget](<-targetCh)
//   config := Cast[*CurrentConfig](<-configCh)
//   channels := []<-chan SkyValue
//   for _, dep := range target.deps {
//     channels = append(channels, dc.ExecuteAsync(ConfiguredBuildTargetKey{dep}))
//   }
//   configuredDeps := WaitAll[*ConfiguredBuildTarget](channels)
//   return ConfiguredBuildTarget{...}
// }

import "sync"

type SkyGraph struct {
	nodes map[SkyKey]*SkyValueWrapper
	mutex sync.RWMutex
}

func NewSkyGraph() *SkyGraph {
	return &SkyGraph{nodes: make(map[SkyKey]*SkyValueWrapper)}
}

func (g *SkyGraph) newDepCollector() DepCollector {
	return DepCollector{g, make(map[SkyKey]struct{})}
}

func (g *SkyGraph) getNode(key SkyKey) (*SkyValueWrapper, bool) {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	v, ok := g.nodes[key]
	return v, ok
}

func (g *SkyGraph) markMaybeStale(key SkyKey) {
	if v, ok := g.getNode(key); ok {
		if v.state == maybeStale {
			// The children will already be maybeStale
			v.state = stale
		} else if v.state == fresh {
			v.state = maybeStale
			for child, _ := range v.dependees {
				g.markMaybeStale(child)
			}
		}
	}
}

func (g *SkyGraph) MarkStale(key SkyKey) {
	if v, ok := g.getNode(key); ok {
		v.state = stale
		for child, _ := range v.dependees {
			g.markMaybeStale(child)
		}
	}
}

func (g *SkyGraph) get(key SkyKey) *SkyValueWrapper {
	v, ok := g.getNode(key)
	if ok {
		return v
	}

	v = newSkyValue(key)
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.nodes[key] = v
	return v
}

// TODO: Handle execute/invalidate roce conditions
// You can perform any number of invalidates and any number of executes safely
// concurrently, but we still need to ensure that you can't execute and
// invalidate at the same time.
func (g *SkyGraph) Execute(key SkyKey) SkyValue {
	value := g.get(key)
	return value.Get(g)
}

func (g *SkyGraph) ExecuteAsync(k SkyKey) <-chan SkyValue {
	ch := make(chan SkyValue)
	go func() {
		ch <- g.Execute(k)
	}()
	return ch
}

func Cast[T SkyValue](val SkyValue) T {
	t, ok := val.(T)
	if !ok {
		panic("Wrong type returned")
	}
	return t
}

func WaitAll[T SkyValue](channels []<-chan SkyValue) []T {
	var results []T
	for _, ch := range channels {
		results = append(results, Cast[T](<-ch))
	}
	return results
}
