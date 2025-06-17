// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"fmt"

	"go.starlark.net/starlark"

	"go.chromium.org/infra/build/gong/gn/parse"
)

// ListValue represents a GN list.
type ListValue struct {
	origin    parse.ParseNode
	iterCount int
	List      []Value
}

func (v *ListValue) valueType() ValueType {
	return ValueTypeList
}

func (v *ListValue) setOrigin(origin parse.ParseNode) {
	v.origin = origin
}

func (v *ListValue) OriginNode() parse.ParseNode {
	return v.origin
}

func (v *ListValue) ToString(_ bool) string {
	result := "["
	for i, value := range v.List {
		if i > 0 {
			result += ", "
		}
		result += value.ToString(true)
	}
	return result + "]"
}

// starlark.Value interface.

func (v ListValue) String() string { return "<gnlist>" }
func (v ListValue) Type() string   { return "gnlist" }
func (ListValue) Freeze() {
	panic("unimplemented")
}
func (v ListValue) Truth() starlark.Bool  { return len(v.List) > 0 }
func (v ListValue) Hash() (uint32, error) { return 0, fmt.Errorf("unhashable type: gnlist") }

// starlark.Iterable interface.

func (v *ListValue) Iterate() starlark.Iterator {
	v.iterCount++
	return &listIterator{
		listValue: v,
	}
}

type listIterator struct {
	listValue *ListValue
	i         int
}

func (it *listIterator) Next(v *starlark.Value) bool {
	if it.i < len(it.listValue.List) {
		*v = starlark.Value(it.listValue.List[it.i])
		it.i++
		return true
	}
	return false
}

func (it *listIterator) Done() {
	it.listValue.iterCount--
}

// starlark.Sequences interface.

func (v ListValue) Len() int { return len(v.List) }

// starlark.Indexable interface.

func (v ListValue) Index(i int) starlark.Value {
	if i < 0 || i >= len(v.List) {
		return starlark.None
	}
	return v.List[i]
}
