// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package build

import (
	"fmt"
	"iter"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/resolve"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

// Scope implements the resolve.MutableScope and resolve.ReadableScope interfaces.
type Scope struct {
	Settings *Settings

	containing *Scope
	values     map[string]record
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
		containing: parent,
		Settings:   parent.Settings,
		values:     make(map[string]record),
	}
}

// DetachFromContaining implements the resolve.MutableScope interface.
func (s *Scope) DetachFromContaining() {
	s.containing = nil
}

// NewNestedScope implements the resolve.ReadableScope interface.
func (s *Scope) NewNestedScope() resolve.MutableScope {
	return NewScopeFromParent(s)
}

// HasValues implements the resolve.ReadableScope interface.
func (s *Scope) HasValues() bool {
	return len(s.values) > 0
}

// Value implements the resolve.ReadableScope interface.
func (s *Scope) Value(ident string, markAsUsed bool) resolve.Value {
	v, _ := s.ValueWithScope(ident, markAsUsed)
	return v
}

// ValueWithScope implements the resolve.ReadableScope interface.
func (s *Scope) ValueWithScope(ident string, markAsUsed bool) (resolve.Value, resolve.ReadableScope) {
	if value, found := s.values[ident]; found {
		if markAsUsed {
			value.used = true
			s.values[ident] = value
		}
		return value.value, s
	}

	// Search in the containing scope.
	if s.containing != nil {
		return s.containing.ValueWithScope(ident, markAsUsed)
	}

	// If there is no containing scope, the parent is the settings object.
	if s.Settings != nil {
		s.Settings.ValueWithScope(ident, markAsUsed)
	}

	// In the event the scope is not associated with a settings object, there is no parent to search.
	return nil, nil
}

// ValueInCurrentScope implements the resolve.ReadableScope interface.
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

// ValuesInCurrentScope implements the resolve.ReadableScope interface.
func (s *Scope) ValuesInCurrentScope() iter.Seq2[string, resolve.Value] {
	return func(yield func(string, resolve.Value) bool) {
		for ident, record := range s.values {
			if !yield(ident, record.value) {
				return
			}
		}
	}
}

// SetValue implements the resolve.MutableScope interface.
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
	for ident, record := range s.values {
		if !record.used {
			help := fmt.Sprintf("You set the variable \"%s\" here and it was unused before it went out of scope.", ident)
			binary, ok := record.value.OriginNode().(*parse.BinaryOpNode)
			if ok && binary.Op.TokenType() == syntax.TokenEqual {
				// Make a nicer error message for normal var sets.
				return syntax.MakeErrorAt(binary.Left.LocationRange().Begin(), nil, "Assignment had no effect.", help)
			} else {
				return parse.MakeErrFromParseNode(record.value.OriginNode(), "Assignment had no effect.", help)
			}
		}
	}
	return nil
}
