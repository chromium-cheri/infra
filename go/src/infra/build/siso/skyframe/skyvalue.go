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
	// Uncalculated
	uncalculated = iota
	// Never recalculate this.
	fresh = iota
	// A transitive dependency is (or was) stale.
	// Recalculate iff the depsHash (hash of *direct* deps) has changed.
	maybeStale = iota
	// Always recalculate this.
	stale = iota
)

type SkyValueWrapper struct {
	key      SkyKey
	hash     skyHash
	depsHash skyHash
	state    int
	deps     []SkyKey
	// set[SkyKey]
	// This can be accessed without a lock.
	dependees sync.Map
	value     SkyValue
	mutex     sync.RWMutex
}

type SkyValue interface {
}

func newSkyValue(key SkyKey) *SkyValueWrapper {
	return &SkyValueWrapper{
		key:   key,
		state: uncalculated,
		deps:  nil,
		value: nil,
	}
}

func (v *SkyValueWrapper) Get(graph *CalculatingSkyGraph) SkyValue {
	v.refresh(graph)
	return v.value
}

func (v *SkyValueWrapper) refreshDeps(graph *CalculatingSkyGraph) {
	// Precondition: Have lock on v
	// Find which deps are stale
	var staleDeps []*SkyValueWrapper
	for _, k := range v.deps {
		dep, _ := graph.graph.getNode(k)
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

func (v *SkyValueWrapper) refreshDepsHash(graph *CalculatingSkyGraph) bool {
	// Precondition: Have lock on v
	// Precondition: Deps are up to date
	var depHashes []skyHash
	for _, k := range v.deps {
		dep, _ := graph.graph.getNode(k)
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

// Returns a boolean indicating whether the value changed.
func (v *SkyValueWrapper) refresh(graph *CalculatingSkyGraph) bool {
	// If refresh is called in parallel, one obtains a lock, ensures its fresh,
	// then the second invocation should immediately return since it's fresh.
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.state == fresh {
		return false
	} else if v.state == maybeStale {
		v.refreshDeps(graph)
		if !v.refreshDepsHash(graph) {
			return false
		}
	}

	dc := graph.depCollector()
	// At this point, existing children should be updated, but new children may
	// not be. However, when depCollector.Execute is called, it should update for
	// us.
	value := v.key.Execute(dc)

	for _, dep := range v.deps {
		graph.graph.get(dep).dependees.Delete(v.key)
	}
	v.deps = dc.collect()
	for _, dep := range v.deps {
		graph.graph.get(dep).dependees.Store(v.key, struct{}{})
	}

	v.state = fresh
	v.refreshDepsHash(graph)

	newHash := skyHash(maphash.Comparable(graph.graph.seed, value))
	// Although it was stale, it evaluated to the same value.
	if v.state == uncalculated || newHash != v.hash {
		v.value = value
		return true
	}
	return false
}
