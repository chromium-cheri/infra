// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

// The package skyframe contains a graph of functions that are either:
// * Pure functions
// * Functions that depend on specific file contents, which can be invalidated when those functions change.
//
// The primary differences between this and bazel's SkyFrame is that Bazel uses a restarting model,
// while we use an async model, treating a chan T as a Future<T>, as such a model better suits go.
//
// To write a skyfunction equivalent to the following:
// func Foo(bar Bar, baz Baz) FooResult { ... }
//
// We would write:
// type FooFunction struct {
//   bar Bar
//   baz Baz
// }
// func Execute(dc *DepCollector) SkyValue { return FooResult{...} }
//
// Calling SkyKeys:
// * To call SkyKeys from other SkyKeys, use the Execute*(DepCollector, OtherFunction{...}).
//   This will register a dependency from the current skyfunction to the other one, thus triggering a change if the dependency becomes stale.
// * To call SkyKeys from outside a SkyKey, use Execute*(CalculatingGraph, MyFunction{...})
//
// Example:
// Execute[*ConfiguredBuildTargetValue](ConfiguredBuildTargetKey{label: "//foo/bar"})
//   returns ConfiguredBuildTarget{...}}
// ch1 := ExecuteAsync[*ConfiguredBuildTargetValue](ConfiguredBuildTargetKey{label: "//foo/bar"})
// ch2 := ExecuteAsync[*ConfiguredBuildTargetValue](ConfiguredBuildTargetKey{label: "//baz"})
// target1 := <-ch1
// target2 := <-ch2
//
// This allows you to execute SkyKeys in parallel easily. For example:
// type ConfiguredBuildTargetKey struct {
//   label string
// }
// func (k ConfiguredBuildTargetKey) Execute(dc *DepCollector) SkyValue {
//   targetCh := ExecuteAsync[*BuildTarget](dc, BuildTargetKey{label: k.label})
//   configCh := ExecuteAsync[*CurrentConfig](dc, CurrentConfigKey{})
//   target := <-targetCh
//   var depKeys []SkyKey
//   for _, dep := range target.deps {
//     depKeys = append(channels, ConfiguredBuildTargetKey{label: dep})
//   }
//   configuredDeps := WaitAll(ExecuteAllAsync[*ConfiguredBuildTarget](dc, depKeys)
//   config := <-configCh
//   return ConfiguredBuildTarget{...}
// }

import (
	"hash/maphash"
	"sync"
)

type SkyGraph struct {
	// Consider the following order of operations:
	// 1. Invalidation triggered on leaf node in thread A
	// 2. Thread A claims the lock for leaf node
	// 3. Request calculation of root node in thread B
	// 4. Thread B claims the lock for the root node.
	// 5. In order to mark the root as potentially stale, thread A attempts to lock the root node.
	// 6. In order to potentially recalculate the leaf, thread B attempts to lock the leaf node
	// 7. Deadlock!
	// We solve this with lock ordering. When the daemon is actively doing something in the CLI
	// (eg. building code), we have a CalculatingSkyGraph, which uses top-down lock ordering.
	// When the FS watcher finds that files have been updated, we have an InvalidatingSkyGraph,
	// which uses bottom-up lock ordering.
	modeMutex sync.Mutex
	seed      maphash.Seed

	// map[SkyKey]*SkyValueWrapper
	// We use a sync.map, since it is optimized for "when multiple goroutines read, write, and overwrite entries for disjoint sets of keys".
	// TODO: Create some kind of expiry policy for nodes. Not really needed until siso has a daemon, though.
	nodes sync.Map
}

func NewSkyGraph() *SkyGraph {
	return &SkyGraph{
		seed: maphash.MakeSeed(),
	}
}

func (g *SkyGraph) getNode(key SkyKey) (*SkyValueWrapper, bool) {
	value, ok := g.nodes.Load(key)
	return value.(*SkyValueWrapper), ok
}

func (g *SkyGraph) get(key SkyKey) *SkyValueWrapper {
	value, _ := g.nodes.LoadOrStore(key, newSkyValue(key))
	return value.(*SkyValueWrapper)
}
