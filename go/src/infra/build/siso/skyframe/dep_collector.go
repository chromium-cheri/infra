// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"sync"
)

type DepCollector struct {
	graph *CalculatingSkyGraph
	// set[SkyKey]
	deps sync.Map
}

func (dc *DepCollector) collect() []SkyKey {
	var deps []SkyKey
	dc.deps.Range(func(k any, _ any) bool {
		sk := k.(SkyKey)
		deps = append(deps, sk)
		return true
	})
	return deps
}

// Executes a SkyKey and resolves it to a value.
func Execute[T SkyValue](g GraphLike, key SkyKey) T {
	dc := g.depCollector()
	dc.deps.Store(key, struct{}{})
	v := dc.graph.graph.get(key)
	// Avoid needing to obtain a write lock.
	v.mutex.RLock()
	if v.state == fresh {
		defer v.mutex.RUnlock()
		return Cast[T](v.value)
	}
	v.mutex.RUnlock()

	return Cast[T](v.Get(dc.graph))
}

// Executes the given set of Skyfunctions in parallel, preserving ordering.
func ExecuteAll[T SkyValue](g GraphLike, keys []SkyKey) []T {
	if len(keys) == 1 {
		return []T{Execute[T](g, keys[0])}
	} else {
		return WaitAll(ExecuteAllAsync[T](g, keys))
	}
}

// Executes a single SkyKey asynchronously.
func ExecuteAsync[T SkyValue](g GraphLike, key SkyKey) <-chan T {
	dc := g.depCollector()
	dc.deps.Store(key, struct{}{})
	// Use a value of 1 to ensure that we can write to the channel without blocking.
	ch := make(chan T, 1)
	v := dc.graph.graph.get(key)
	// Avoid needing to obtain a write lock and start a goroutine.
	v.mutex.RLock()
	if v.state == fresh {
		defer v.mutex.RUnlock()
		ch <- Cast[T](v.value)
		return ch
	}
	v.mutex.RUnlock()

	go func() {
		ch <- Cast[T](v.Get(dc.graph))
	}()
	return ch
}

// Executes many SkyKeys asynchronously, preserving ordering in the returned list.
func ExecuteAllAsync[T SkyValue](g GraphLike, keys []SkyKey) []<-chan T {
	var chans []<-chan T
	for _, key := range keys {
		chans = append(chans, ExecuteAsync[T](g, key))
	}
	return chans
}

func Cast[T SkyValue](val SkyValue) T {
	// In the future, we might add a nicer error message, so make it a function despite being short.
	return val.(T)
}

// Collects the values from the channels into values.
func WaitAll[T SkyValue](channels []<-chan T) []T {
	var results []T
	for _, ch := range channels {
		results = append(results, <-ch)
	}
	return results
}
