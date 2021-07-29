// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filterexp

import (
	"fmt"

	"github.com/google/cel-go/cel"
	"go.chromium.org/luci/common/errors"

	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

type Kind string

const (
	UnknownKind     Kind = "unknown"
	ZeroKind        Kind = "zero"
	ConstantKind    Kind = "constant"
	IdentifierKind  Kind = "identifier"
	ApplicationKind Kind = "application"
)

var Comparisons = map[string]bool{
	"_<_":  true,
	"_<=_": true,
	"_==_": true,
	"_>=_": true,
	"_>_":  true,
}

// A well-formed expression is a constant (an int or a string)
// or an application consisting of head and a tail of expressions.
//
// Alternative #1: an expression is a constant.
// Alternative #2: an expression is a symbol.
// Alternative #3: an expression is a fixed function applied to
//                 a list of arguments.
type Expression interface {
	GetKind() Kind
}

type Constant struct {
	Value interface{}
}

func (c *Constant) GetKind() Kind {
	return ConstantKind
}

type Identifier struct {
	Value string
}

func (i *Identifier) GetKind() Kind {
	return IdentifierKind
}

type Application struct {
	Head string
	Tail []Expression
}

func (a *Application) GetKind() Kind {
	return ApplicationKind
}

// Parse takes a program and produces a sequence of expressions
// that are implicitly combined with and.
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

	for {
		if len(hopper) == 0 {
			break
		}
		current := hopper[0]
		hopper = hopper[1:]
		switch v := current.ExprKind.(type) {
		case *exprpb.Expr_CallExpr:
			c := v.CallExpr
			switch c.Function {
			case "_&&_":
				var err error
				hopper, err = processConjunct(hopper, c)
				if err != nil {
					return nil, errors.Annotate(err, "parse").Err()
				}
			default:
				if Comparisons[c.Function] {
					var err error
					out, err = processComparison(out, c)
					if err != nil {
						return nil, errors.Annotate(err, "parse").Err()
					}
				} else {
					return nil, fmt.Errorf("parse: unsupported top-level function %q", c.Function)
				}
			}
		default:
			return nil, errors.New("parse: unrecognized type")
		}
	}

	return out, nil
}

func NewIdentifier(identifier string) Expression {
	return &Identifier{identifier}
}

func NewConstant(constant interface{}) Expression {
	return &Constant{constant}
}

func NewCall(head string, tail ...Expression) Expression {
	return &Application{
		Head: head,
		Tail: tail,
	}
}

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

func extractConstantValue(e *exprpb.Constant) (interface{}, error) {
	switch v := e.ConstantKind.(type) {
	case *exprpb.Constant_StringValue:
		return v.StringValue, nil
	default:
		return nil, errors.New("extract constant value: not implemented")
	}
}
