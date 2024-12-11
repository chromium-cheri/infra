// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"context"
	"testing"
)

// Declare a global variable to simulate the non-pure entrypoint into skyframe.
var plusValue int = 10

type IntValue struct {
	n int
}

type PlusKey struct {
	n int
}

func (k PlusKey) skyValue(ctx context.Context, dc *DepCollector) SkyValue { return k.impl(ctx, dc) }
func (k PlusKey) impl(ctx context.Context, dc *DepCollector) *IntValue {
	return &IntValue{k.n + plusValue}
}

type AddKey struct {
	a int
	b int
}

func (k AddKey) skyValue(ctx context.Context, dc *DepCollector) SkyValue { return k.impl(ctx, dc) }
func (k AddKey) impl(ctx context.Context, dc *DepCollector) *IntValue {
	aCh := ExecuteAsync(ctx, dc, PlusKey{k.a})
	b := Execute(ctx, dc, PlusKey{k.b})
	a := <-aCh

	return &IntValue{a.n + b.n}
}

func TestGraph(t *testing.T) {
	g := NewSkyGraph()
	ctx := context.Background()
	{
		graph := g.Calculating()
		value := Execute(ctx, graph, PlusKey{5})
		if value.n != 15 {
			t.Errorf("Execute(PlusKey{5}) = %v, want IntValue{15}", value)
		}

		value = Execute(ctx, graph, AddKey{a: 1, b: 2})
		if value.n != 23 {
			t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{23}", value)
		}

		// Simulate a change to the external world
		plusValue = 1

		// It should still be cached.
		value = Execute(ctx, graph, PlusKey{5})
		if value.n != 15 {
			t.Errorf("Execute(PlusKey{5}) = %v, want IntValue{15}", value)
		}

		value = Execute(ctx, graph, AddKey{a: 1, b: 2})
		if value.n != 23 {
			t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{23}", value)
		}
		graph.Close()
	}

	{
		graph := g.Invalidating()
		graph.MarkStale(PlusKey{1})
		graph.MarkStale(PlusKey{5})
		graph.Close()
	}

	{
		graph := g.Calculating()
		// It should no longer be cached.
		value := Execute(ctx, graph, PlusKey{5})
		if value.n != 6 {
			t.Errorf("Execute(PlusKey{5}) = %v, want IntValue{6}", value)
		}

		// The 2 should still be cached to 12, but the 1 should be re-evaluated to 2.
		value = Execute(ctx, graph, AddKey{a: 1, b: 2})
		if value.n != 14 {
			t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{14}", value)
		}

		values := WaitAll(ExecuteAllAsyncOrdered(ctx, graph, []AddKey{
			{a: 1, b: 2},
			{a: 9, b: 9},
		}))
		if len(values) != 2 || values[0].n != 14 || values[1].n != 20 {
			t.Errorf("ExecuteAllAsync(AddKey{1, 2}, AddKey{9, 9}) = %v, want [->IntValue{14}, ->IntValue{20}]", value)
		}
		graph.Close()
	}

}
