// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// FilterExp is a wrapper around CEL. CEL has APIs for parsing as well as
// something akin to sandboxed evaluation of expressions.
//
// For the moment, we are only using the parsing functionality.

package filterexp

import (
	"github.com/google/cel-go/cel"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/gae/service/datastore"
)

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
	Ast    *cel.Ast
	Issues *cel.Issues
}

// Parse takes a possibly empty environment and a program and returns the result of parsing the expression.
//
// Unlike the underlying env.Parse, Parse guarantees that if the returned error is nil, then the parse tree is well-formed.
//
func Parse(env *cel.Env, program string) (*ParseResult, error) {
	if env == nil {
		return nil, errors.New("parse: cannot create parse tree from nil environment")
	}
	ast, issues := env.Parse(program)
	if err := issues.Err(); err != nil {
		return nil, errors.Annotate(err, "parse").Err()
	}
	return &ParseResult{
		Ast:    ast,
		Issues: issues,
	}, nil
}

func ApplyParsedQuery(q *datastore.Query, parseResult *ParseResult) (*datastore.Query, error) {
	return nil, errors.New("not implemented")
}
