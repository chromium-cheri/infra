// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"go.starlark.net/starlark"
	starsyntax "go.starlark.net/syntax"

	"go.chromium.org/infra/build/gong/gn/parse"
)

// StringValue represents a GN string.
type StringValue struct {
	origin parse.ParseNode
	value  string
}

func (v *StringValue) valueType() ValueType {
	return ValueTypeString
}

func (v *StringValue) setOrigin(origin parse.ParseNode) {
	v.origin = origin
}

func (v *StringValue) OriginNode() parse.ParseNode {
	return v.origin
}

func (v *StringValue) GNString(quoteString bool) string {
	// Direct port of the C++ GN string quotation logic.
	// This includes iterating through char instead of runes.
	if quoteString {
		result := "\""
		hangingBackslash := false
		for i := range len(v.value) {
			ch := v.value[i]
			// If the last character was a literal backslash and the next
			// character could form a valid escape sequence, we need to insert
			// an extra backslash to prevent that.
			if hangingBackslash && (ch == '$' || ch == '"' || ch == '\\') {
				result += "\\"
			}
			// If the next character is a dollar sign or double quote, it needs
			// to be escaped; otherwise it can be printed as is.
			if ch == '$' || ch == '"' {
				result += "\\"
			}
			result += string(ch)
			hangingBackslash = ch == '\\'
		}
		// Again, we need to prevent the closing double quotes from becoming
		// an escape sequence.
		if hangingBackslash {
			result += "\\"
		}
		result += "\""
		return result
	}
	return v.value
}

// starlark.Value interface.

func (v StringValue) String() string        { return starsyntax.Quote(v.value, false) }
func (v StringValue) Type() string          { return "gnstring" }
func (StringValue) Freeze()                 {} // immutable
func (v StringValue) Truth() starlark.Bool  { return len(v.value) > 0 }
func (v StringValue) Hash() (uint32, error) { return starlark.String(v.value).Hash() }
