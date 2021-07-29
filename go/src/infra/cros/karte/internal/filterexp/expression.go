// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:generate stringer -type=Kind

package filterexp

import (
	"fmt"

	"github.com/google/cel-go/cel"
	"go.chromium.org/luci/common/errors"

	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

// Kind is the kind of an expression. An expression can be a constant, which is
// a golang value, an identifier, which is something like a field name (i.e. it
// appears as an identifier in the query string) or an application, which is
// a function application.
type Kind int

const (
  // UnkownKind is a default kind used in cases where no kind is applicable.
	UnknownKind Kind = iota
  // ConstantKind is the kind of a constant expression.
	ConstantKind
  // IdentifierKind is the kind of an identifier.
	IdentifierKind
  // ApplicationKind is the kind of a function application.
	ApplicationKind
)

// Comparisons are the valid comparisons.
var Comparisons = map[string]bool{
	"_<_":  true,
	"_<=_": true,
	"_==_": true,
	"_>=_": true,
	"_>_":  true,
}

// An Expression is a constant (an int or a string)
// or an application consisting of head and a tail of expressions.
//
// Alternative #1: an expression is a constant.
// Alternative #2: an expression is a symbol.
// Alternative #3: an expression is a fixed function applied to
//                 a list of arguments.
type Expression interface {
	// Get the kind of an expression.
	GetKind() Kind
	// Get the arity of an application, or
	// an error if the expression is not an application.
	Arity() (int, error)
}

// A Constant is a golang constant such as "foo" or 4.
type Constant struct {
	Value interface{}
}

// GetKind gets the kind of a constant.
func (c *Constant) GetKind() Kind {
	return ConstantKind
}

// Arity returns the arity of an expression. A constant does not have an arity
// since it doesn't have any arguments.
func (c *Constant) Arity() (int, error) {
	return 0, fmt.Errorf("constant %q does not have an arity", c.Value)
}

// An identifier is a free variable in a filter expression.
type Identifier struct {
	Value string
}

// GetKind gets the kind of an identifier.
func (i *Identifier) GetKind() Kind {
	return IdentifierKind
}

// Arity returns the arity of an expression. An identifier does not have an arity
// since it doesn't have any arguments.
func (i *Identifier) Arity() (int, error) {
	return 0, fmt.Errorf("identifier %q does not have an arity", i.Value)
}

// An application is a function application. This is the only kind of node that
// branches. Anything that takes arguments, whether a connective (&&), a predicate (<=), or
// a function, is treated as a function application.
type Application struct {
	Head string
	Tail []Expression
}

// GetKind gets the kind of an application.
func (a *Application) GetKind() Kind {
	return ApplicationKind
}

// Arity returns the arity of a function call.
// The arity of a function call is the number of arguments to the function call.
func (a *Application) Arity() (int, error) {
	return len(a.Tail), nil
}

// Parse takes a program and produces a list of expressions.
// The expressions returned by parse should be interpreted as implicitly joined together with "and".
func Parse(program string) ([]Expression, error) {
	if program == "" {
		return nil, nil
	}
	env, err := cel.NewEnv()
	if err != nil {
		return nil, errors.Annotate(err, "parse").Err()
	}
	ast, issues := env.Parse(program)
	if err := issues.Err(); err != nil {
		return nil, errors.Annotate(err, "parse").Err()
	}

	out := []Expression{}

	hopper := []*exprpb.Expr{ast.Expr()}

  // As long as the hopper is non-empty, we grab the rightmost element of the hopper.
  // If it is an expression headed by "_&&_", we take its arguments and add them back to the stack.
  // If the expression is headed by a comparison, we add that comparison to "out", the list of all
  // expressions. This kind of traversal results in the rightmost child of any AST node being considered
  // before the others temporally, so at the very end we will have to reverse the order of out.
	for {
		if len(hopper) == 0 {
			break
		}
		current := hopper[len(hopper)-1]
		hopper = hopper[0 : len(hopper)-1]
		v, ok := current.ExprKind.(*exprpb.Expr_CallExpr)
		if !ok {
			return nil, errors.New("parse: unexpected expression kind")
		}
		c := v.CallExpr
		switch {
		case c.Function == "_&&_":
			var err error
			hopper, err = processConjunct(hopper, c)
			if err != nil {
				return nil, errors.Annotate(err, "parse").Err()
			}
		case Comparisons[c.Function]:
			var err error
			out, err = processComparison(out, c)
			if err != nil {
				return nil, errors.Annotate(err, "parse").Err()
			}
		default:
			return nil, fmt.Errorf("parse: unsupported top-level function %q", c.Function)
		}
	}

  // In order to preserve the linear order of the conjuncts, we must reverse the list.
	revOut := []Expression{}
	for i := len(out) - 1; i >= 0; i-- {
		revOut = append(revOut, out[i])
	}

	return revOut, nil
}

// NewIdentifier produces a new identifier expression.
func NewIdentifier(identifier string) Expression {
	return &Identifier{identifier}
}

// NewConstant produces a new constant expression.
func NewConstant(constant interface{}) Expression {
	return &Constant{constant}
}

// NewCall produces a new application expression.
func NewCall(head string, tail ...Expression) Expression {
	return &Application{
		Head: head,
		Tail: tail,
	}
}

// ProcessConjunct takes a list of expressions to analyze and a current expression that is headed by "_&&_".
// It then takes the arguments of this expression and adds them back to hopper.
//
// This function invalidates the argument hopper.
//
// It is intended to be called in the following way:
//
//   hopper, ... = processConjunct(hopper, ...)
//
func processConjunct(hopper []*exprpb.Expr, e *exprpb.Expr_Call) ([]*exprpb.Expr, error) {
	for _, item := range e.Args {
		switch v := item.ExprKind.(type) {
		case *exprpb.Expr_CallExpr:
			var newExpr exprpb.Expr
			newExpr.ExprKind = v
			hopper = append(hopper, &newExpr)
		default:
			return nil, errors.New("process conjunct: not a call expression")
		}
	}
	return hopper, nil
}

// ProcessComparison takes a list of expressions to be emitted and a current expression that is headed by a
// a comparator. It then produces an expression and adds it to the list of expressions to be emitted.
//
// This function invalidates the argument conjuncts.
//
// It is intended to be called in the following way:
//
//   out, ... = processComparison(out, ...)
//
func processComparison(conjuncts []Expression, e *exprpb.Expr_Call) ([]Expression, error) {
	var newExpr Application
	newExpr.Head = e.Function
	for _, item := range e.Args {
		switch v := item.ExprKind.(type) {
		case *exprpb.Expr_ConstExpr:
			val, err := extractConstantValue(v.ConstExpr)
			if err != nil {
				return nil, errors.Annotate(err, "parse comparison").Err()
			}
			newExpr.Tail = append(newExpr.Tail, NewConstant(val))
		case *exprpb.Expr_IdentExpr:
			newExpr.Tail = append(newExpr.Tail, NewIdentifier(v.IdentExpr.Name))
		default:
			return nil, errors.New("process comparison: unknown argument type")
		}
	}
	conjuncts = append(conjuncts, &newExpr)
	return conjuncts, nil
}

// ExtractConstantValue extracts the golang value from a constant and ensure that it has
// a supported type.
func extractConstantValue(e *exprpb.Constant) (interface{}, error) {
	switch v := e.ConstantKind.(type) {
	case *exprpb.Constant_StringValue:
		return v.StringValue, nil
	default:
		return nil, errors.New("extract constant value: not implemented")
	}
}
