// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"fmt"
	"iter"
	"maps"
	"slices"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/resolve"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

// Scope implements the resolve.MutableScope and resolve.ReadableScope interfaces.
type Scope struct {
	Settings *Settings

	parent *Scope
	values map[string]record
}

type record struct {
	used  bool // Set to true when the variable is used.
	value resolve.Value
}

// NewScopeFromSettings creates a new scope from a settings object.
func NewScopeFromSettings(settings *Settings) *Scope {
	return &Scope{
		Settings: settings,
		values:   make(map[string]record),
	}
}

// NewScopeFromParent creates a new scope from a parent scope.
func NewScopeFromParent(parent *Scope) *Scope {
	return &Scope{
		parent:   parent,
		Settings: parent.Settings,
		values:   make(map[string]record),
	}
}

// DetachFromParent detaches the scope from its parent.
func (s *Scope) DetachFromParent() {
	s.parent = nil
}

// NewNestedScope implements the resolve.ReadableScope interface
// by returning the Scope object from NewScopeFromParent.
func (s *Scope) NewNestedScope() resolve.MutableScope {
	return NewScopeFromParent(s)
}

// HasValues returns whether this scope has values set.
func (s *Scope) HasValues() bool {
	return len(s.values) > 0
}

// Value returns the value in the current scope if found, or recursively searches parent scopes until found.
//
// If markAsUsed is true, we mark the variable used for the purposes of unused variable tracking.
func (s *Scope) Value(ident string, markAsUsed bool) resolve.Value {
	v, _ := s.ValueWithScope(ident, markAsUsed)
	return v
}

// ValueWithScope returns the value in the current scope if found, or recursively searches parent scopes until found.
// The scope the value was found in is also returned, which could be a non-mutable scope.
//
// If markAsUsed is true, we mark the variable used for the purposes of unused variable tracking.
func (s *Scope) ValueWithScope(ident string, markAsUsed bool) (resolve.Value, resolve.ReadableScope) {
	if value, found := s.values[ident]; found {
		if markAsUsed {
			value.used = true
			s.values[ident] = value
		}
		return value.value, s
	}

	// Search in the containing scope.
	if s.parent != nil {
		return s.parent.ValueWithScope(ident, markAsUsed)
	}

	// If there is no containing scope, the parent is the settings object.
	if s.Settings != nil {
		s.Settings.ValueWithScope(ident, markAsUsed)
	}

	// In the event the scope is not associated with a settings object, there is no parent to search.
	return nil, nil
}

// ValueWithScope returns the value in the current scope if found.
func (s *Scope) ValueInCurrentScope(ident string, markAsUsed bool) resolve.Value {
	if value, found := s.values[ident]; found {
		if markAsUsed {
			value.used = true
			s.values[ident] = value
		}
		return value.value
	}
	return nil
}

// ValuesInCurrentScope returns an iterator over the values in the current scope.
//
// In order to satisfy resolve.ReadableScope's expectation that the keys are in sorted order,
// thie function will perform a pre-sort of the underlying map's keys.
func (s *Scope) ValuesInCurrentScope() iter.Seq2[string, resolve.Value] {
	return func(yield func(string, resolve.Value) bool) {
		for _, ident := range slices.Sorted(maps.Keys(s.values)) {
			record := s.values[ident]
			if !yield(ident, record.value) {
				return
			}
		}
	}
}

// SetValue sets the value in the current scope with the origin node for error reporting purposes.
func (s *Scope) SetValue(ident string, v resolve.Value, setNode parse.ParseNode) resolve.Value {
	s.values[ident] = record{
		used:  false,
		value: v.CopyWithOrigin(setNode),
	}
	return v
}

// CheckForUnusedVars checks the scope to see if any values were set but not used, and fills in
// the error if they were.
func (s *Scope) CheckForUnusedVars() error {
	// To maintain behavioral compatibility with C++ GN, sort the map by keys first.
	for _, ident := range slices.Sorted(maps.Keys(s.values)) {
		record := s.values[ident]
		if !record.used {
			help := fmt.Sprintf("You set the variable %q here and it was unused before it went out of scope.", ident)
			binary, ok := record.value.OriginNode().(*parse.BinaryOpNode)
			if ok && binary.Op.TokenType() == syntax.TokenEqual {
				// Make a nicer error message for normal var sets.
				return syntax.MakeErrorAt(binary.Left.LocationRange().Begin(), nil, "Assignment had no effect.", help)
			}
			return parse.MakeErrFromParseNode(record.value.OriginNode(), "Assignment had no effect.", help)
		}
	}
	return nil
}
