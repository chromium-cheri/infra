// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import "context"

// CalculatingSkyGraph provides the ability to execute functions in a SkyGraph.
// When you are finished with it, it needs to be unlocked.
// It provides no methods, instead relying on the free functions Execute* (methods cannot be generic in go).
type CalculatingSkyGraph struct {
	graph *SkyGraph
}

// Close makes the graph available for either future calculations or future invalidates.
func (g *CalculatingSkyGraph) Close() {
	g.graph.owner <- g.graph
}

// GraphLike allows you to call Execute* on both a DepCollector and a CalculatingSkyGraph
// (corresponding to inside and outside a SkyFunction respectively).
type GraphLike interface {
	DepCollector() *DepCollector
}

func (g *CalculatingSkyGraph) DepCollector() *DepCollector {
	return &DepCollector{graph: g, deps: make(map[*skyNode]struct{})}
}

func (dc *DepCollector) DepCollector() *DepCollector {
	return dc
}

// Ideally, the syntax would be MyKey{...}.Execute(graph) -> MyValue
// However, go doesn't support generic methods, so we do Execute(graph, MyKey{...}).

// Here's where the magic happens. This is the public API for the skygraph.
// Internally, we store it all as generic type-unsafe SkyKeys and SkyValues, but we use
// generics here to wrap the outer layer, both to make it type-safe and to make it ergonomic to use.

// Execute executes a SkyFunction and resolves it to a value.
func Execute[V SkyValue](ctx context.Context, g GraphLike, key SkyKeyReturning[V]) V {
	dc := g.DepCollector()
	v := dc.graph.graph.getOrDefault(key)
	dc.deps[v] = struct{}{}
	// Optimization: Avoid needing to obtain a write lock.
	v.mutex.RLock()
	if v.state == fresh {
		defer v.mutex.RUnlock()
		return v.value.(V)
	}
	v.mutex.RUnlock()

	return v.Get(ctx, dc.graph).(V)
}

// ExecuteAll executes the given set of SkyFunctions in parallel, preserving ordering.
func ExecuteAll[V SkyValue, K SkyKeyReturning[V]](ctx context.Context, g GraphLike, keys []K) []V {
	if len(keys) == 1 {
		// Optimization: stay in same thread.
		return []V{Execute(ctx, g, keys[0])}
	} else {
		return WaitAll(ExecuteAllAsyncOrdered(ctx, g, keys))
	}
}

// ExecuteAsync triggers execution of a single SkyFunction asynchronously.
func ExecuteAsync[V SkyValue](ctx context.Context, g GraphLike, key SkyKeyReturning[V]) <-chan V {
	ch := make(chan V, 1)
	executeAsync(ctx, g, key, ch)
	return ch
}

func executeAsync[V SkyValue](ctx context.Context, g GraphLike, key SkyKeyReturning[V], ch chan V) {
	dc := g.DepCollector()
	v := dc.graph.graph.getOrDefault(key)
	dc.deps[v] = struct{}{}

	// Optimization: Avoid needing to obtain a write lock and start a goroutine.
	v.mutex.RLock()
	if v.state == fresh {
		ch <- v.value.(V)
		v.mutex.RUnlock()
	} else {
		v.mutex.RUnlock()
		go func() {
			ch <- v.Get(ctx, dc.graph).(V)
		}()
	}
}

// ExecuteAllAsyncOrdered executes many SkyFunctions asynchronously, preserving ordering in the returned list.
func ExecuteAllAsyncOrdered[V SkyValue, K SkyKeyReturning[V]](ctx context.Context, g GraphLike, keys []K) []<-chan V {
	var chans []<-chan V
	for _, key := range keys {
		chans = append(chans, ExecuteAsync(ctx, g, key))
	}
	return chans
}

// ExecuteAllAsyncUnordered executes many SkyFunctions asynchronously, returning them in order of completion
func ExecuteAllAsyncUnordered[V SkyValue, K SkyKeyReturning[V]](ctx context.Context, g GraphLike, keys []K) <-chan V {
	ch := make(chan V, len(keys))
	for _, key := range keys {
		executeAsync(ctx, g, key, ch)
	}
	return ch
}

// WaitAll waits for a list of channels to complete, and returns their values.
func WaitAll[T SkyValue](channels []<-chan T) []T {
	var results []T
	for _, ch := range channels {
		results = append(results, <-ch)
	}
	return results
}
