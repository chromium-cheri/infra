// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"sync"
)

const (
	// Never rerun this.
	fresh = iota
	// The transitive dependencies are stale, so we need to rerun if they changed.
	maybeStale = iota
	// The node definitely needs re-execution.
	stale = iota
)

type SkyValueWrapper struct {
	key   SkyKey
	state int
	deps  map[SkyKey]struct{}
	// TODO: This should be a weak reference to allow for garbage collection.
	// Weak references won't be released until go 1.24 in February 2025 though.
	// https://github.com/golang/go/issues/67552
	dependees map[SkyKey]struct{}
	value     SkyValue
	mutex     sync.RWMutex
}

type SkyValue interface {
	Equals(SkyValue) bool
}

// Distinguish from nil to ensure that nil is a valid result.
type UncalculatedValue struct{}

func (v *UncalculatedValue) Equals(_ SkyValue) bool { return false }

func newSkyValue(key SkyKey) *SkyValueWrapper {
	return &SkyValueWrapper{
		key:       key,
		state:     stale,
		value:     &UncalculatedValue{},
		deps:      make(map[SkyKey]struct{}),
		dependees: make(map[SkyKey]struct{}),
	}
}

func (v *SkyValueWrapper) Get(graph *SkyGraph) SkyValue {
	v.mutex.RLock()

	if v.state == fresh {
		// Avoid needing to obtain a write lock.
		defer v.mutex.RUnlock()
		return v.value
	}
	v.mutex.RUnlock()

	_, val := v.refresh(graph)
	return val
}

// Returns a boolean indicating whether the value changed.
func (v *SkyValueWrapper) refresh(graph *SkyGraph) (bool, SkyValue) {
	// If refresh is called sequentially, one obtains a lock, ensures its fresh,
	// then the second invocation should immediately return since it's fresh.
	v.mutex.Lock()
	defer v.mutex.Unlock()
	if v.state == fresh {
		return false, v.value
	}
	// At this point, if we were to invoke v.key.Execute, it should work.
	// However, we find any excuse we can to avoid doing so in order to improve
	// caching performance.
	var staleDeps []*SkyValueWrapper
	for k, _ := range v.deps {
		dep := graph.get(k)
		if dep.state != fresh {
			staleDeps = append(staleDeps, dep)
		}
	}

	if len(staleDeps) == 0 && v.state == maybeStale {
		return false, v.value
	}

	var wg sync.WaitGroup
	wg.Add(len(staleDeps))
	var changed bool
	for _, parent := range staleDeps {
		go func() {
			defer wg.Done()
			parentChanged, _ := parent.refresh(graph)
			if parentChanged {
				changed = true
			}
		}()
	}

	wg.Wait()
	if !changed && v.state == maybeStale {
		return false, v.value
	}

	dc := graph.newDepCollector()
	// At this point, exsiting children should be updated, but new children may
	// not be. However, when depCollector.Execute is called, it should update for
	// us.
	value := v.key.Execute(&dc)
	// It's stale, but it re-evaluated to the same value
	if v.value.Equals(value) {
		return false, v.value
	}

	for dep, _ := range v.deps {
		delete(graph.get(dep).dependees, v.key)
	}
	v.deps = dc.collect()
	for dep, _ := range v.deps {
		graph.get(dep).dependees[v.key] = struct{}{}
	}

	v.value = value
	v.state = fresh
	return true, v.value
}
