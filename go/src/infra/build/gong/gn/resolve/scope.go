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
	DetachFromContaining()
	SetValue(ident string, value Value, setNode parse.ParseNode) Value
}

// ReadableScope represents a readable scope.
//
// A readable scope can always have new child scopes attached to it,
// but it may not necessarily allow values to be set on it.
type ReadableScope interface {
	NewNestedScope() MutableScope
	HasValues() bool
	Value(ident string, markAsUsed bool) Value
	ValueWithScope(ident string, markAsUsed bool) (Value, ReadableScope)
	ValueInCurrentScope(ident string, markAsUsed bool) Value
	ValuesInCurrentScope() iter.Seq2[string, Value]
}
