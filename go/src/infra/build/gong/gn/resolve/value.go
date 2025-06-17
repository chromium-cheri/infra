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
	// ToString returns a GN-compatible string representation of the value.
	// If the value is a GN string, quoteString controls whether to quote all special characters.
	// quoteString is ignored for all other value types.
	// For a Python/Starlark-like representation, use String() instead.
	ToString(quoteString bool) string
}

func describeValueType(t ValueType) string {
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

// MakeErrFromParseNode makes an error at the provided value.
func MakeErrFromValue(value Value, message string, helpText string) syntax.Error {
	return syntax.MakeErrorAt(
		value.OriginNode().LocationRange().Begin(),
		[]syntax.LocationRange{value.OriginNode().LocationRange()},
		message,
		helpText)
}

// VerifyValueTypeIs returns whether the value type is expected, and also
// returns a user-facing error that references the parse node if it not.
func VerifyValueTypeIs(v Value, t ValueType) (bool, error) {
	if v.valueType() == t {
		return true, nil
	}
	return false, parse.MakeErrFromParseNode(v.OriginNode(),
		fmt.Sprintf("This is not a %s. Instead I see a %s = true",
			describeValueType(t),
			describeValueType(v.valueType())), "")
}
