// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"fmt"

	"go.starlark.net/starlark"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

type ValueType int

const (
	ValueTypeNone ValueType = iota
	ValueTypeBoolean
	ValueTypeInteger
	ValueTypeString
	ValueTypeList
)

func (t ValueType) String() string {
	switch t {
	case ValueTypeNone:
		return "none"
	case ValueTypeBoolean:
		return "boolean"
	case ValueTypeInteger:
		return "integer"
	case ValueTypeString:
		return "string"
	case ValueTypeList:
		return "list"
	default:
		return "UNKNOWN"
	}
}

// Value represents a variable value in the interpreter.
type Value interface {
	starlark.Value
	// valueType is a convenience method to allow this package to
	// check a value's type without casting to a concrete type.
	valueType() ValueType
	// setOrigin is a convenience method to allow this package to set
	// the origin of a value without casting to a concrete type.
	setOrigin(parse.ParseNode)
	// OriginNode returns the origin parse node of the value.
	OriginNode() parse.ParseNode
	// GNString returns a GN-compatible string representation of the value.
	// If it's a StringValue, quoteString controls whether to quote all special characters.
	// quoteString is ignored for all other value types.
	// For a Python/Starlark-like representation, use [String] instead.
	GNString(quoteString bool) string
}

// MakeErrFromParseNode makes an error at the provided value.
func MakeErrFromValue(value Value, message, helpText string) error {
	return syntax.MakeErrorAt(
		value.OriginNode().LocationRange().Begin(),
		[]syntax.LocationRange{value.OriginNode().LocationRange()},
		message,
		helpText)
}

// VerifyValueTypeIs returns a user-facing error that references the parse node
// if the value isn't the expected type.
func VerifyValueTypeIs(v Value, t ValueType) error {
	if v.valueType() == t {
		return nil
	}
	return parse.MakeErrFromParseNode(v.OriginNode(),
		fmt.Sprintf("This is not a %s. Instead I see a %s = true",
			t.String(),
			v.valueType().String()), "")
}
