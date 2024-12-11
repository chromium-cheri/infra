// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

/*
Package skyframe contains a graph of functions that are either:
* Pure functions
* Functions that depend on specific file contents, which can be invalidated when those functions change.

Terminology:
* Each type matching SkyKey is a different function (eg. FooKey -> Foo), and is called a SkyFunction
* Each instance of a SkyKey is a function call (eg. FooKey{1, "a"} -> Foo(1, "a")
* The return value is a SkyValue

Internals:
The primary differences between this and bazel's SkyFrame is that Bazel uses a restarting model,
while we use an async model, treating a chan T as a Future<T>, as such a model better suits go's concurrency model.

To write a skyframe equivalent to the following:
func Foo(bar Bar, baz Baz) FooResult { ... }

We would write:
type FooKey struct {
  bar Bar
  baz Baz
}
func (k FooKey) skyValue(dc *DepCollector) SkyValue { return k.impl() }
func (k FooKey) impl(dc *DepCollector) *FooValue { return FooValue{...} }

Calling SkyKeys:
* To call SkyKeys from other SkyKeys, use the Execute*(DepCollector, OtherFunction{...}).
  This will register a dependency from the current skyfunction to the other one, thus triggering a change if the dependency becomes stale.
* To call SkyKeys from outside a SkyKey, use Execute*(CalculatingGraph, MyFunction{...})

Example:
Execute[*ConfiguredBuildTargetValue](ConfiguredBuildTargetKey{label: "//foo/bar"})
  returns ConfiguredBuildTarget{...}}
ch1 := ExecuteAsync(dc, ConfiguredBuildTargetKey{label: "//foo/bar"})
ch2 := ExecuteAsync(dc, ConfiguredBuildTargetKey{label: "//baz"})
target1 := <-ch1
target2 := <-ch2

This allows you to execute SkyKeys in parallel easily. For example:
type ConfiguredBuildTargetKey struct {
  label string
}
func (k ConfiguredBuildTargetKey) Execute(dc *DepCollector) SkyValue {
  targetCh := ExecuteAsync(dc, BuildTargetKey{label: k.label})
  configCh := ExecuteAsync(dc, CurrentConfigKey{})
  target := <-targetCh
  var depKeys []SkyKey
  for _, dep := range target.deps {
    depKeys = append(channels, ConfiguredBuildTargetKey{label: dep})
  }
  configuredDeps := WaitAll(ExecuteAllAsync(dc, depKeys)
  config := <-configCh
  return ConfiguredBuildTarget{...}
}
*/

import (
	"hash/maphash"
	"sync"
)

// SkyGraph provides multithreaded, safe access to a function call graph and cache.
// It has two modes - calculating and invalidating, and only allows access to one
// mode at a time to prevent doadlocks.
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

	// Use this channel as a mutex.
	owner chan *SkyGraph

	seed maphash.Seed

	// map[SkyKey]*SkyNode
	// We use a sync.map, since it is optimized for accessing disjoint keys, which is what this will likely do.
	// TODO: Create some kind of expiry policy for nodes. Not really needed until siso has a daemon, though.
	// Doing so will probably need dependees of nodes to be weak pointers, which is only released on go 1.24.
	nodes sync.Map
}

func NewSkyGraph() *SkyGraph {
	g := &SkyGraph{
		seed: maphash.MakeSeed(),
		owner: make(chan *SkyGraph, 1),
	}
	g.owner <- g
	return g
}

func (g *SkyGraph) get(key SkyKey) (*skyNode, bool) {
	value, ok := g.nodes.Load(key)
	return value.(*skyNode), ok
}

func (g *SkyGraph) getOrDefault(key SkyKey) *skyNode {
	value, _ := g.nodes.LoadOrStore(key, newNode(key))
	return value.(*skyNode)
}

// Calculating switches the SkyGraph to calculating mode and returns it.
func (g *SkyGraph) Calculating() *CalculatingSkyGraph {
	return &CalculatingSkyGraph{graph: <-g.owner}
}

// Invalidating switches the SkyGraph to invalidating mode and returns it.
func (g *SkyGraph) Invalidating() InvalidatingSkyGraph {
	return InvalidatingSkyGraph{graph: <-g.owner}
}
