// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parse

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"infra/build/gong/gn/syntax"
)

func TestDump(t *testing.T) {
	for _, tc := range []struct {
		input ParseNode
		want  parseNodeDump
	}{
		{
			input: &BlockNode{
				BeginToken: syntax.MakeToken(syntax.TokenLeftBrace, "{"),
				End: EndNode{
					Value: syntax.MakeToken(syntax.TokenRightBrace, "}"),
				},
				Statements: []ParseNode{&LiteralNode{
					Token: syntax.MakeToken(syntax.TokenInteger, "1"),
				}},
			},
			want: parseNodeDump{
				Type: "BLOCK",
				Children: []parseNodeDump{
					{
						Type:  "LITERAL",
						Value: "1",
					},
				},
				BeginToken: "{",
				End: &parseNodeDump{
					Type:  "END",
					Value: "}",
				},
			},
		},
		{
			input: &FunctionCallNode{
				Function: syntax.MakeToken(syntax.TokenIdentifier, "print"),
				Args: &ListNode{
					BeginToken: syntax.MakeToken(syntax.TokenLeftParen, "("),
					End: EndNode{
						Value: syntax.MakeToken(syntax.TokenRightParen, ")"),
					},
				},
			},
			want: parseNodeDump{
				Type:  "FUNCTION",
				Value: "print",
				Children: []parseNodeDump{
					{
						Type:       "LIST",
						BeginToken: "(",
						Children:   []parseNodeDump{},
						End: &parseNodeDump{
							Type:  "END",
							Value: ")",
						},
					},
				},
			},
		},
		{
			input: &LiteralNode{
				Token: syntax.MakeToken(syntax.TokenInteger, "123"),
			},
			want: parseNodeDump{
				Type:  "LITERAL",
				Value: "123",
			},
		},
	} {
		got := tc.input.Dump()
		if diff := cmp.Diff(tc.want, got); diff != "" {
			t.Errorf("JSONNode(); diff (-want +got):\n%s", diff)
		}
	}
}

func TestRenderDumpAsText(t *testing.T) {
	for _, tc := range []struct {
		input    ParseNode
		want     string
		wantText string
	}{
		{
			input: &LiteralNode{
				Token: syntax.MakeToken(syntax.TokenInteger, "123"),
			},
			wantText: "LITERAL(123)\n",
		},
		{
			input: &UnaryOpNode{
				Op: syntax.MakeToken(syntax.TokenBang, "!"),
				Operand: &LiteralNode{
					Token: syntax.MakeToken(syntax.TokenFalse, "false"),
				},
			},
			wantText: "UNARY_OP(!)\n LITERAL(false)\n",
		},
		{
			input: &IdentifierNode{
				Value: syntax.MakeToken(syntax.TokenIdentifier, "foo"),
			},
			wantText: "IDENTIFIER(foo)\n",
		},
		{
			input: &BlockCommentNode{
				Comment: syntax.MakeToken(syntax.TokenBlockComment, "# Comment"),
			},
			wantText: "BLOCK_COMMENT(# Comment)\n",
		},
	} {
		got, err := RenderDumpAsText(tc.input.Dump(), 0)
		if err != nil {
			t.Errorf("RenderJSONNodeToText() = _, %v, want nil error", err)
			return
		}
		if got != tc.wantText {
			t.Errorf("RenderJSONNodeToText() = %s, _, want %s", got, tc.wantText)
		}
	}
}
