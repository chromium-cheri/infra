// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"fmt"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

type opSide string

const (
	opSideLeft  opSide = "left"
	opSideRight opSide = "right"
)

func executeOpSide(opNode *parse.BinaryOpNode, side opSide, scope *Scope) (Value, error) {
	var node parse.Node
	switch side {
	case opSideLeft:
		node = opNode.Left
	case opSideRight:
		node = opNode.Right
	default:
		return nil, fmt.Errorf("%q is not a valid side", side)
	}
	value, err := ExecuteNode(node, scope)
	if err != nil {
		return nil, err
	}
	if value == nil || value.valueType() == ValueTypeNone {
		return nil, syntax.MakeErrorAt(
			opNode.LocationRange().Begin(),
			[]syntax.LocationRange{opNode.LocationRange(), node.LocationRange()},
			syntax.ErrTypeMismatch,
			"Operator requires a value.",
			fmt.Sprintf("This thing on the %s does not evaluate to a value.", side))
	}
	return value, nil
}

func executeBinaryOperator(scope *Scope, opNode *parse.BinaryOpNode) (Value, error) {
	// Operators that do not require pre-evaluation of both LHS/RHS.
	switch opNode.Op.TokenType() {
	case syntax.TokenEqual,
		syntax.TokenPlusEquals,
		syntax.TokenMinusEquals:
		return nil, parse.MakeErrFromNode(opNode, syntax.ErrNotImplemented,
			"Not implemented", "Operators mutating an lvalue aren't implemented yet.")

	// ||, &&.
	case syntax.TokenBooleanOr:
		return nil, parse.MakeErrFromNode(opNode, syntax.ErrNotImplemented,
			"Not implemented", "|| isn't implemented yet.")
	case syntax.TokenBooleanAnd:
		return nil, parse.MakeErrFromNode(opNode, syntax.ErrNotImplemented,
			"Not implemented", "&& isn't implemented yet.")
	}

	// All other operators require pre-evaluation of both LHS/RHS.
	leftValue, err := executeOpSide(opNode, "left", scope)
	if err != nil {
		return nil, err
	}
	rightValue, err := executeOpSide(opNode, "right", scope)
	if err != nil {
		return nil, err
	}

	switch opNode.Op.TokenType() {
	// +, -.
	case syntax.TokenMinus:
		return nil, parse.MakeErrFromNode(opNode, syntax.ErrNotImplemented,
			"Not implemented", "- isn't implemented yet.")
	case syntax.TokenPlus:
		return nil, parse.MakeErrFromNode(opNode, syntax.ErrNotImplemented,
			"Not implemented", "+ isn't implemented yet.")

	// ==, !=.
	case syntax.TokenEqualEqual:
		if leftValue.Equal(rightValue) {
			return &BooleanValue{origin: opNode, value: true}, nil
		}
		return &BooleanValue{origin: opNode, value: false}, nil
	case syntax.TokenNotEqual:
		if leftValue.Equal(rightValue) {
			return &BooleanValue{origin: opNode, value: false}, nil
		}
		return &BooleanValue{origin: opNode, value: true}, nil

	// >=, <=, >, <.
	case syntax.TokenGreaterEqual,
		syntax.TokenLessEqual,
		syntax.TokenGreaterThan,
		syntax.TokenLessThan:
		lv, ok1 := leftValue.(*IntegerValue)
		rv, ok2 := rightValue.(*IntegerValue)
		if !ok1 || !ok2 {
			return nil, syntax.MakeErrorAt(
				opNode.LocationRange().Begin(),
				[]syntax.LocationRange{
					opNode.LocationRange(),
					leftValue.OriginNode().LocationRange(),
					rightValue.OriginNode().LocationRange(),
				},
				syntax.ErrTypeMismatch,
				"Comparison requires two integers.",
				"This operator can only compare two integers.")
		}
		switch opNode.Op.TokenType() {
		case syntax.TokenGreaterEqual:
			return &BooleanValue{origin: opNode, value: lv.value >= rv.value}, nil
		case syntax.TokenLessEqual:
			return &BooleanValue{origin: opNode, value: lv.value <= rv.value}, nil
		case syntax.TokenGreaterThan:
			return &BooleanValue{origin: opNode, value: lv.value > rv.value}, nil
		case syntax.TokenLessThan:
			return &BooleanValue{origin: opNode, value: lv.value < rv.value}, nil
		default:
			return nil, fmt.Errorf("non-exhaustive switch")
		}
	}

	return nil, parse.MakeErrFromNode(opNode, syntax.ErrInvalidAST,
		"Invalid AST", fmt.Sprintf("Unrecognized binary operation %q", opNode.Op.Value()))
}
