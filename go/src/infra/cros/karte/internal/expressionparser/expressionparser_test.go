// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package expressionparser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	exprpb "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
	"google.golang.org/protobuf/testing/protocmp"
)

// TestEnv tests creating an empty environment.
func TestEnv(t *testing.T) {
	_ = mustMakeEnv()
}

// TestParse tests that parsing a simple expression produces the
// intended result.
func TestParse(t *testing.T) {
	expected := exprpb.Expr{
		Id: 1,
		ExprKind: &exprpb.Expr_CallExpr{
			CallExpr: &exprpb.Expr_Call{
				Function: "a",
			},
		},
	}

	res := Parse(nil, `a()`)
	if res.Issues != nil {
		t.Error(res.Issues)
	}
	if diff := cmp.Diff(expected, res.Ast.Expr(), protocmp.Transform(), cmpopts.IgnoreUnexported(exprpb.Expr{})); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
