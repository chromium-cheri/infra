// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"testing"

	"go.chromium.org/infra/build/gong/gn/parse"
	"go.chromium.org/infra/build/gong/gn/syntax"
)

func TestExecuteNode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		node    parse.ParseNode
		scope   *Scope
		want    Value
		wantErr bool
	}{
		{
			name: "access_undefined_base",
			node: &parse.AccessorNode{
				Base:   syntax.MakeToken(syntax.TokenIdentifier, "a"),
				Member: &parse.IdentifierNode{Value: syntax.MakeToken(syntax.TokenIdentifier, "b")},
			},
			scope: &Scope{
				// The access should fail because a is not defined.
				values: map[string]record{},
			},
			wantErr: true,
		},
		{
			name: "access_undefined_member",
			node: &parse.AccessorNode{
				Base:   syntax.MakeToken(syntax.TokenIdentifier, "a"),
				Member: &parse.IdentifierNode{Value: syntax.MakeToken(syntax.TokenIdentifier, "b")},
			},
			scope: &Scope{
				values: map[string]record{
					// Define a as a Scope. It should still fail because b isn't defined.
					"a": {value: &ScopeValue{
						scope: &Scope{
							values: map[string]record{},
						},
					}},
				},
			},
			wantErr: true,
		},
		{
			name: "access_scope_member",
			node: &parse.AccessorNode{
				Base:   syntax.MakeToken(syntax.TokenIdentifier, "a"),
				Member: &parse.IdentifierNode{Value: syntax.MakeToken(syntax.TokenIdentifier, "b")},
			},
			scope: &Scope{
				values: map[string]record{
					"a": {value: &ScopeValue{
						scope: &Scope{
							// Define b, accessor should succeed now.
							values: map[string]record{
								"b": {value: &IntegerValue{value: 42}},
							},
						},
					}},
				},
			},
			want:    &IntegerValue{value: 42},
			wantErr: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ExecuteNode(tc.node, tc.scope)
			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Errorf("ExecuteNode(%T, %T) = %q, %v; want %q; err=%v", tc.node, tc.scope, got, err, tc.want, tc.wantErr)
				return
			}
			if got != nil && !got.Equal(tc.want) {
				t.Errorf("ExecuteNode(%T, %T) = %v; want %v", tc.node, tc.scope, got, tc.want)
			}
		})
	}
}
