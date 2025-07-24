// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

func TestBinaryOps(t *testing.T) {
	for _, tc := range []struct {
		name        string
		scope       *Scope
		node        *parse.BinaryOpNode
		want        Value
		wantErrKind syntax.ErrKind
	}{
		{
			name:  "integers_equal",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenEqualEqual, "=="),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_not_equal",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenEqualEqual, "=="),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			want:        &BooleanValue{value: false},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_not_equal_operator",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenNotEqual, "!="),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_greater_than",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenGreaterThan, ">"),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_greater_than_or_equal",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenGreaterEqual, ">="),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_less_than",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenLessThan, "<"),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "integers_less_than_or_equal",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenLessEqual, "<="),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			want:        &BooleanValue{value: true},
			wantErrKind: syntax.ErrNone,
		},
		{
			name:  "type_mismatch_comparison",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenLessThan, "<"),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenString, `"2"`)},
			},
			wantErrKind: syntax.ErrTypeMismatch,
		},
		{
			name:  "not_implemented_plus",
			scope: &Scope{},
			node: &parse.BinaryOpNode{
				Op:    syntax.MakeToken(syntax.TokenPlus, "+"),
				Left:  &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "1")},
				Right: &parse.LiteralNode{Token: syntax.MakeToken(syntax.TokenInteger, "2")},
			},
			wantErrKind: syntax.ErrNotImplemented,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := executeBinaryOperator(tc.scope, tc.node)
			wantErr := tc.wantErrKind != syntax.ErrNone
			gotErr := err != nil

			if gotErr != wantErr {
				t.Fatalf("executeBinaryOperator(%T, %T): got err=%v, wantErrKind=%v", tc.node, tc.scope, err, tc.wantErrKind)
			}

			if gotErr {
				if match, gotErrKind := syntax.AsErrKind(err, tc.wantErrKind); match == nil {
					t.Fatalf("executeBinaryOperator(%T, %T): got err=%v (kind %s), wantErrKind=%s", tc.node, tc.scope, err, gotErrKind, tc.wantErrKind)
				}
				return
			}

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("executeBinaryOperator(%T, %T); diff -want +got:\n%s", tc.node, tc.scope, diff)
			}
		})
	}
}
