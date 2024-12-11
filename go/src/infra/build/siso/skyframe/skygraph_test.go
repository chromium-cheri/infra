// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"testing"
)

// Declare a global variable to simulate the non-pure entrypoint into skyframe.
var plusValue int = 10

type IntResult struct {
	n int
}

type PlusFunction struct {
	n int
}

func (k PlusFunction) Execute(_ *DepCollector) SkyValue {
	return &IntResult{k.n + plusValue}
}

type AddFunction struct {
	a int
	b int
}

func (k AddFunction) Execute(dc *DepCollector) SkyValue {
	a := <-ExecuteAsync[*IntResult](dc, PlusFunction{k.a})
	b := <-ExecuteAsync[*IntResult](dc, PlusFunction{k.b})

	return &IntResult{a.n + b.n}
}

// TODO: You can pass in &PlusFunction instead of PlusFunction and then everything breaks?
// Is there a way we can fix that?
func TestGraph(t *testing.T) {
	g := NewSkyGraph()
	{
		graph := g.Calculating()
		value := Execute[*IntResult](graph, PlusFunction{5})
		if value.n != 15 {
			t.Errorf("Execute(PlusFunction{5}) = %v, want IntResult{15}", value)
		}

		value = Execute[*IntResult](graph, AddFunction{a: 1, b: 2})
		if value.n != 23 {
			t.Errorf("Execute(AddFunction{1, 2}) = %v, want IntResult{23}", value)
		}

		// Simulate a change to the external world
		plusValue = 1

		// It should still be cached.
		value = Execute[*IntResult](graph, PlusFunction{5})
		if value.n != 15 {
			t.Errorf("Execute(PlusFunction{5}) = %v, want IntResult{15}", value)
		}

		value = Execute[*IntResult](graph, AddFunction{a: 1, b: 2})
		if value.n != 23 {
			t.Errorf("Execute(AddFunction{1, 2}) = %v, want IntResult{23}", value)
		}
		graph.Unlock()
	}

	{
		graph := g.Invalidating()
		graph.MarkStale(PlusFunction{1})
		graph.MarkStale(PlusFunction{5})
		graph.Unlock()
	}

	{
		graph := g.Calculating()
		// It should no longer be cached.
		value := Execute[*IntResult](graph, PlusFunction{5})
		if value.n != 6 {
			t.Errorf("Execute(PlusFunction{5}) = %v, want IntResult{6}", value)
		}

		// The 2 should still be cached to 12, but the 1 should be re-evaluated to 2.
		value = Execute[*IntResult](graph, AddFunction{a: 1, b: 2})
		if value.n != 14 {
			t.Errorf("Execute(AddFunction{1, 2}) = %v, want IntResult{14}", value)
		}

		values := WaitAll(ExecuteAllAsync[*IntResult](graph, []SkyKey{
			AddFunction{a: 1, b: 2},
			AddFunction{a: 9, b: 9},
		}))
		if len(values) != 2 || values[0].n != 14 || values[1].n != 20 {
			t.Errorf("ExecuteAllAsync(AddFunction{1, 2}, AddFunction{9, 9}) = %v, want [->IntResult{14}, ->IntResult{20}]", value)
		}
		graph.Unlock()
	}

}
