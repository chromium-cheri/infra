// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resolve

import (
	"testing"

	"go.chromium.org/infra/build/gong/gn/parse"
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
			name:    "blockcomment_nothing",
			node:    &parse.BlockCommentNode{},
			scope:   &Scope{},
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
