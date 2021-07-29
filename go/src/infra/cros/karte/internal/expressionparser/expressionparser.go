// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package expressionparser

import (
	"errors"

	"github.com/google/cel-go/cel"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/protobuf/encoding/protojson"
)

// ExpressionParser is a wrapper around cel. Cel has APIs for parsing as well as
// something akin to sandboxed evaluation of expressions.
//
// For the moment, we are only using the parsing functionality.

// MustMakeEnv produces a new, empty environment.
func mustMakeEnv() *cel.Env {
	env, err := cel.NewEnv()
	if err != nil {
		panic(err)
	}
	return env
}

// ParseResult stores the environment, AST, and reported issues
// that result from parsing an expression.
type ParseResult struct {
	Env    *cel.Env
	Ast    *cel.Ast
	Issues *cel.Issues
}

// Parse takes a possibly empty environment and a program and returns the result of parsing the expression.
func Parse(env *cel.Env, program string) *ParseResult {
	if env == nil {
		env = mustMakeEnv()
	}
	ast, issues := env.Parse(program)
	return &ParseResult{
		Env:    env,
		Ast:    ast,
		Issues: issues,
	}
}

// MarshalIndent marshals the JSON corresponding to an AST.
func MarshalIndent(ast *cel.Ast, indent string) (string, error) {
	msg, err := protojson.MarshalOptions{
		Indent: indent,
	}.Marshal(ast.Expr())
	if err != nil {
		return "", err
	}
	return string(msg), nil
}

func ApplyParsedQuery(q *datastore.Query, parseResult *ParseResult) (*datastore.Query, error) {
	return nil, errors.New("not implemented")
}
