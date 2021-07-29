// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package expression

import (
	"fmt"

	"github.com/google/cel-go/cel"
	"go.chromium.org/luci/common/errors"

	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
)

const and = "and"
const read = "read"

type Kind int

const (
	UnknownKind Kind = iota
	ZeroKind
	ConstantKind
	SymbolKind
	ApplicationKind
	MultipleKind
)

var KindRepr = map[Kind]string{
	UnknownKind:     "unknown",
	ZeroKind:        "zero",
	ConstantKind:    "constant",
	SymbolKind:      "symbol",
	ApplicationKind: "application",
	MultipleKind:    "multiple",
}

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
type Expression struct {
	Constant interface{}
	Symbol   string
	Head     string
	Tail     []*Expression
}

func (e *Expression) GetKind() Kind {
	if e == nil {
		return UnknownKind
	}
	kinds := 0
	out := UnknownKind
	if e.Constant != nil {
		kinds++
		out = ConstantKind
	}
	if e.Symbol != "" {
		kinds++
		out = SymbolKind
	}
	if e.Head != "" {
		kinds++
		out = ApplicationKind
	}
	switch kinds {
	case 0:
		return ZeroKind
	case 1:
		return out
	}
	return MultipleKind
}

func Parse(program string) (*Expression, error) {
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

	out := []*Expression{}

	hopper := []*exprpb.Expr{ast.Expr()}

	for true {
		if len(hopper) == 0 {
			break
		}
		current := hopper[0]
		hopper = hopper[1:len(hopper)]
		switch v := current.ExprKind.(type) {
		case *exprpb.Expr_CallExpr:
			c := v.CallExpr
			switch c.Function {
			case "_&&_":
				if err := processDisjunct(&hopper, c); err != nil {
					return nil, errors.Annotate(err, "parse").Err()
				}
			default:
				if Comparisons[c.Function] {
					if err := processComparison(&out, c); err != nil {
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

	if len(out) == 1 {
		return out[0], nil
	}
	return &Expression{
		Head: and,
		Tail: out,
	}, nil
}

func NewIdentifier(identifier string) *Expression {
	return &Expression{
		Head: read,
		Tail: []*Expression{&Expression{
			Symbol: identifier,
		}},
	}
}

func NewConstant(constant interface{}) *Expression {
	return &Expression{
		Constant: constant,
	}
}

func NewCall(head string, tail ...*Expression) *Expression {
	return &Expression{
		Head: head,
		Tail: tail,
	}
}

func processDisjunct(hopper *[]*exprpb.Expr, e *exprpb.Expr_Call) error {
	for _, item := range e.Args {
		switch v := item.ExprKind.(type) {
		case *exprpb.Expr_CallExpr:
			var newExpr exprpb.Expr
			newExpr.ExprKind = v
			*hopper = append(*hopper, &newExpr)
		default:
			return errors.New("process disjunct: not a call expression")
		}
	}
	return nil
}

func processComparison(disjuncts *[]*Expression, e *exprpb.Expr_Call) error {
	var newExpr Expression
	newExpr.Head = e.Function
	for _, item := range e.Args {
		switch v := item.ExprKind.(type) {
		case *exprpb.Expr_ConstExpr:
			val, err := extractConstantValue(v.ConstExpr)
			if err != nil {
				return errors.Annotate(err, "parse comparison").Err()
			}
			newExpr.Tail = append(newExpr.Tail, &Expression{
				Constant: val,
			})
		case *exprpb.Expr_IdentExpr:
			newExpr.Tail = append(newExpr.Tail, &Expression{
				Head: read,
				Tail: []*Expression{
					&Expression{
						Symbol: v.IdentExpr.Name,
					},
				},
			})
		default:
			return errors.New("process comparison: unknown argument type")
		}
	}
	*disjuncts = append(*disjuncts, &newExpr)
	return nil
}

func extractConstantValue(e *exprpb.Constant) (interface{}, error) {
	switch v := e.ConstantKind.(type) {
	case *exprpb.Constant_StringValue:
		return v.StringValue, nil
	default:
		return nil, errors.New("extract constant value: not implemented")
	}
}
