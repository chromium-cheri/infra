// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package skyframe

import (
	"testing"
)

// Declare a global variable to simulate the non-pure entrypoint into skyframe.
var plusValue int = 10

type IntValue struct {
	n int
}

func (lhs *IntValue) Equals(other SkyValue) bool {
	rhs, ok := other.(*IntValue)
	return ok && lhs.n == rhs.n
}

type PlusValueKey struct {
	n int
}

func (k PlusValueKey) Execute(_ *DepCollector) SkyValue {
	return &IntValue{k.n + plusValue}
}

type AddKey struct {
	a int
	b int
}

func (k AddKey) Execute(dc *DepCollector) SkyValue {
	chanA := dc.ExecuteAsync(PlusValueKey{k.a})
	chanB := dc.ExecuteAsync(PlusValueKey{k.b})

	a, ok := (<-chanA).(*IntValue)
	if !ok {
		panic("a")
	}

	b, ok := (<-chanB).(*IntValue)
	if !ok {
		panic("b")
	}
	return &IntValue{a.n + b.n}
}

// TODO: You can pass in &PlusValueKey instead of PlusValueKey and then everything breaks?
// Is there a way we can fix that?
func TestGraph(t *testing.T) {
	graph := NewSkyGraph()
	value := Cast[*IntValue](graph.Execute(PlusValueKey{5}))
	if value.n != 15 {
		t.Errorf("Execute(PlusValueKey{5}) = %v, want IntValue{15}", value)
	}

	value = Cast[*IntValue](graph.Execute(AddKey{a: 1, b: 2}))
	if value.n != 23 {
		t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{23}", value)
	}

	// Simulate a change to the external world
	plusValue = 1

	// It should still be cached.
	value = Cast[*IntValue](graph.Execute(PlusValueKey{5}))
	if value.n != 15 {
		t.Errorf("Execute(PlusValueKey{5}) = %v, want IntValue{15}", value)
	}

	value = Cast[*IntValue](graph.Execute(AddKey{a: 1, b: 2}))
	if value.n != 23 {
		t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{23}", value)
	}

	graph.MarkStale(PlusValueKey{1})
	graph.MarkStale(PlusValueKey{5})

	// It should no longer be cached.
	value = Cast[*IntValue](graph.Execute(PlusValueKey{5}))
	if value.n != 6 {
		t.Errorf("Execute(PlusValueKey{5}) = %v, want IntValue{6}", value)
	}

	// The 2 should still be cached to 12, but the 1 should be re-evaluated to 2.
	value = Cast[*IntValue](graph.Execute(AddKey{a: 1, b: 2}))
	if value.n != 14 {
		t.Errorf("Execute(AddKey{1, 2}) = %v, want IntValue{14}", value)
	}

	values := WaitAll[*IntValue]([]<-chan SkyValue{
		graph.ExecuteAsync(AddKey{a: 1, b: 2}),
		graph.ExecuteAsync(AddKey{a: 9, b: 9}),
	})
	if len(values) != 2 || values[0].n != 14 || values[1].n != 20 {
		t.Errorf("WaitAll(ExecuteAsync(AddKey{1, 2}, Execute(AddKey{9, 9}))) = %v, want [IntValue{14}, IntValue{20}]", value)
	}

}
