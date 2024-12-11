// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"context"
	"hash/maphash"
	"slices"
	"sync"
)

// Use a type alias here so we can easily change it out later if we want less collisions.
type skyHash uint64

const (
	// Always recalculate this, and ignore hashes.
	uncalculated = iota
	// Always recalculate this.
	stale = iota
	// A transitive dependency is (or was) stale.
	// Recalculate iff the depsHash (hash of *direct* deps) has changed.
	maybeStale = iota
	// Never recalculate this.
	fresh = iota
)

type skyNode struct {
	// The key this node is asosciated with. Must be immutable.
	key SkyKey
	// The hash of the *output* of the SkyKey
	hash skyHash
	// The hash of [dep.hash for dep in deps]
	depsHash skyHash
	// See the enum above.
	state int
	deps  []*skyNode
	// set[*SkyValueWrapper]
	// This can be accessed without a lock.
	dependees sync.Map
	value     SkyValue
	mutex     sync.RWMutex
}

// A SkyValue is the output of a SkyKey.
// For now, a SkyValue can be any type, but we may impose additional constraints in the future.
type SkyValue any

func newNode(key SkyKey) *skyNode {
	return &skyNode{
		key:   key,
		state: uncalculated,
		deps:  nil,
		value: nil,
	}
}

// Get returns the value of a node in a graph, forcing it to re-evaluate if required.
func (n *skyNode) Get(ctx context.Context, graph *CalculatingSkyGraph) SkyValue {
	n.refresh(ctx, graph)
	return n.value
}

// refreshDeps refreshes the stale direct dependencies of a node.
// Precondition: Have lock on v
func (n *skyNode) refreshDeps(ctx context.Context, graph *CalculatingSkyGraph) {
	var staleDeps []*skyNode
	for _, dep := range n.deps {
		if dep.state != fresh {
			staleDeps = append(staleDeps, dep)
		}
	}

	nStale := len(staleDeps)
	if nStale == 1 {
		// Optimization: Avoid starting new threads.
		staleDeps[0].refresh(ctx, graph)
	} else if nStale > 1 {
		var wg sync.WaitGroup
		wg.Add(nStale)
		for _, dep := range staleDeps {
			go func() {
				defer wg.Done()
				dep.refresh(ctx, graph)
			}()
		}
		wg.Wait()
	}
}

// refreshDepsHash recalculates the hash of dependencies.
// It returns true if the hash has changed.
// Precondition: Have lock on v
// Precondition: Direct deps are fresh
func (n *skyNode) refreshDepsHash() bool {
	var depHashes []skyHash
	for _, dep := range n.deps {
		depHashes = append(depHashes, dep.hash)
	}
	slices.Sort(depHashes)

	var h maphash.Hash
	for _, depHash := range depHashes {
		maphash.WriteComparable(&h, depHash)
	}
	newDepsHash := skyHash(h.Sum64())
	changed := newDepsHash != n.depsHash
	n.depsHash = newDepsHash
	return changed
}

// refresh ensures the node is fresh.
// It returns true if the hash has changed.
func (n *skyNode) refresh(ctx context.Context, graph *CalculatingSkyGraph) bool {
	// If refresh is called in parallel, one obtains a lock, ensures its fresh,
	// then the second invocation should immediately return since it's fresh.
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.state == fresh {
		return false
	} else if n.state == maybeStale {
		// Refreshing the deps is completely optional. However, it allows us an early exit.
		n.refreshDeps(ctx, graph)
		if !n.refreshDepsHash() {
			// Turns out our deps weren't stale after all.
			n.state = fresh
			return false
		}
	}

	dc := graph.DepCollector()
	// At this point, children may still not be fresh, and we may be missing children.
	// This should update the children.
	value := n.key.skyValue(ctx, dc)

	// Here, we delete all incoming edges, then recreate them.
	// A diff *may* be faster, but no point optimizing before profiling.
	for _, dep := range n.deps {
		dep.dependees.Delete(n)
	}
	n.deps = dc.collect()
	for _, dep := range n.deps {
		dep.dependees.Store(n, struct{}{})
	}

	n.state = fresh
	n.refreshDepsHash()

	newHash := skyHash(maphash.Comparable(graph.graph.seed, value))
	// Although it was stale, it evaluated to the same value.
	if n.state == uncalculated || newHash != n.hash {
		n.value = value
		return true
	}
	return false
}
