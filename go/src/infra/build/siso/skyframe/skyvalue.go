// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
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

type SkyNode struct {
	// The key this node is asosciated with. Must be immutable.
	key      SkyKey
	// The hash of the *output* of the SkyKey
	hash     skyHash
	// The hash of [dep.hash for dep in deps]
	depsHash skyHash
	// See the enum above.
	state    int
	deps     []*SkyNode
	// set[*SkyValueWrapper]
	// This can be accessed without a lock.
	dependees sync.Map
	value     SkyValue
	mutex     sync.RWMutex
}

// A SkyValue is the output of a SkyKey.
// For now, a SkyValue can be any type, but we may impose additional constraints in the future.
type SkyValue interface {}

func newNode(key SkyKey) *SkyNode {
	return &SkyNode{
		key:   key,
		state: uncalculated,
		deps:  nil,
		value: nil,
	}
}

// Get returns the value of a node in a graph, forcing it to re-evaluate if required.
func (v *SkyNode) Get(graph *CalculatingSkyGraph) SkyValue {
	v.refresh(graph)
	return v.value
}

// refreshDeps refreshes the stale direct dependencies of a node.
// Precondition: Have lock on v
func (v *SkyNode) refreshDeps(graph *CalculatingSkyGraph) {
	var staleDeps []*SkyNode
	for _, dep := range v.deps {
		if dep.state != fresh {
			staleDeps = append(staleDeps, dep)
		}
	}

	nStale := len(staleDeps)
	if nStale == 1 {
		// Optimization: Avoid starting new threads.
		staleDeps[0].refresh(graph)
	} else if nStale > 1 {
		var wg sync.WaitGroup
		wg.Add(nStale)
		for _, dep := range staleDeps {
			go func() {
				defer wg.Done()
				dep.refresh(graph)
			}()
		}
		wg.Wait()
	}
}

// refreshDepsHash recalculates the hash of dependencies.
// It returns true if the hash has changed.
// Precondition: Have lock on v
// Precondition: Direct deps are fresh
func (v *SkyNode) refreshDepsHash() bool {
	var depHashes []skyHash
	for _, dep := range v.deps {
		depHashes = append(depHashes, dep.hash)
	}
	slices.Sort(depHashes)

	var h maphash.Hash
	for _, depHash := range depHashes {
		maphash.WriteComparable(&h, depHash)
	}
	newDepsHash := skyHash(h.Sum64())
	changed := newDepsHash != v.depsHash
	v.depsHash = newDepsHash
	return changed
}

// refresh ensures the node is fresh. 
// It returns true if the hash has changed.
func (v *SkyNode) refresh(graph *CalculatingSkyGraph) bool {
	// If refresh is called in parallel, one obtains a lock, ensures its fresh,
	// then the second invocation should immediately return since it's fresh.
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.state == fresh {
		return false
	} else if v.state == maybeStale {
		v.refreshDeps(graph)
		if !v.refreshDepsHash() {
			return false
		}
	}

	dc := graph.depCollector()
	// At this point, existing children should be updated, but new children may
	// not be. However, when depCollector.Execute is called, it should update for
	// us.
	value := v.key.skyValue(dc)

	for _, dep := range v.deps {
		dep.dependees.Delete(v)
	}
	v.deps = dc.collect()
	for _, dep := range v.deps {
		dep.dependees.Store(v, struct{}{})
	}

	v.state = fresh
	v.refreshDepsHash()

	newHash := skyHash(maphash.Comparable(graph.graph.seed, value))
	// Although it was stale, it evaluated to the same value.
	if v.state == uncalculated || newHash != v.hash {
		v.value = value
		return true
	}
	return false
}
