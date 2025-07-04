// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"iter"

	"go.chromium.org/infra/build/gong/gn/parse"
)

// MutableScope represents a mutable scope.
//
// Scopes are nested. Writing goes into the current scope, reading checks
// values through containing scopes until a match is found or there are no
// more containing scopes.
type MutableScope interface {
	ReadableScope
	// DetachFromParent clears any references to containing scopes.
	// This scope will now be self-sufficient.
	DetachFromParent()
	// SetValue sets the value in the scope.
	// The setNode indicates the statement that caused the set, for displaying errors later.
	SetValue(ident string, value Value, setNode parse.ParseNode) Value
}

// ReadableScope represents a readable scope.
//
// A readable scope can always have new child scopes attached to it,
// but it may not necessarily allow values to be set on it.
type ReadableScope interface {
	// NewNestedScope creates a dependent scope.
	NewNestedScope() MutableScope
	// HasValues returns true if the scope has any values set.
	HasValues() bool
	// Value gets the value with the ident in the current scope if found,
	// otherwise recursively searches containing scopes until a match is found
	// or there are no more containing scopes.
	//
	// markAsUsed should be set if the variable is being read in a way that
	// should count for unused variable checking.
	// This may be ignored if the implementation doesn't support unused variable checking.
	Value(ident string, markAsUsed bool) Value
	// ValueWithScope gets the value with the ident and which scope it was found in.
	// If the value was provided programmatically (like host_cpu),
	// the returned scope will be nil.
	//
	// markAsUsed should be set if the variable is being read in a way that
	// should count for unused variable checking.
	// This may be ignored if the implementation doesn't support unused variable checking.
	ValueWithScope(ident string, markAsUsed bool) (Value, ReadableScope)
	// ValueInCurrentScope gets the value with the ident in the current scope if found.
	// It does not search in parent scopes.
	//
	// markAsUsed should be set if the variable is being read in a way that
	// should count for unused variable checking.
	// This may be ignored if the implementation doesn't support unused variable checking.
	ValueInCurrentScope(ident string, markAsUsed bool) Value
	// ValuesInCurrentScope returns an iterator over all values set in the current scope,
	// without going to the parent scopes.
	//
	// Implementations are expected to return keys in sorted order, in order to maintain
	// compatible behavior with C++ GN.
	ValuesInCurrentScope() iter.Seq2[string, Value]
}
