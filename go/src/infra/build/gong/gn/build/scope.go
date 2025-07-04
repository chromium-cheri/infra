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

func NewScopeFromSettings(settings *Settings) *Scope {
	return &Scope{
		Settings: settings,
		values:   make(map[string]record),
	}
}

func NewScopeFromParent(parent *Scope) *Scope {
	return &Scope{
		containing: parent,
		Settings:   parent.Settings,
		values:     make(map[string]record),
	}
}

func (s *Scope) NewNestedScope() resolve.MutableScope {
	return NewScopeFromParent(s)
}

func (s *Scope) DetachFromContaining() {
	s.containing = nil
}

func (s *Scope) HasValues() bool {
	return len(s.values) > 0
}

func (s *Scope) Value(ident string, markAsUsed bool) resolve.Value {
	v, _ := s.ValueWithScope(ident, markAsUsed)
	return v
}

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

func (s *Scope) ValuesInCurrentScope() iter.Seq2[string, resolve.Value] {
	return func(yield func(string, resolve.Value) bool) {
		for ident, record := range s.values {
			if !yield(ident, record.value) {
				return
			}
		}
	}
}

func (s *Scope) SetValue(ident string, v resolve.Value, setNode parse.ParseNode) resolve.Value {
	s.values[ident] = record{
		used:  false,
		value: v.CopyWithOrigin(setNode),
	}
	return v
}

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
