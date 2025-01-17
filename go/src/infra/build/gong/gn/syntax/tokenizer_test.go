// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package syntax

import (
	"testing"

	"infra/build/gong/gn/fs"
)

func TestTokenizer(t *testing.T) {
	for _, tc := range []struct {
		input    string
		expected []Token
	}{
		{
			input:    "",
			expected: []Token{},
		},
		{
			input:    "  \r \n \r\n",
			expected: []Token{},
		},
		{
			input: "  foo ",
			expected: []Token{
				{tokenType: TokenIdentifier, value: "foo"},
			},
		},
		{
			input: "  123 -123 ",
			expected: []Token{
				{tokenType: TokenInteger, value: "123"},
				{tokenType: TokenInteger, value: "-123"},
			},
		},
		{
			input: "  123-123 ",
			expected: []Token{
				{tokenType: TokenInteger, value: "123"},
				{tokenType: TokenInteger, value: "-123"},
			},
		},
		{
			input: `  "foo" "bar\"baz" "asdf\\" `,
			expected: []Token{
				{tokenType: TokenString, value: `"foo"`},
				{tokenType: TokenString, value: `"bar\"baz"`},
				{tokenType: TokenString, value: `"asdf\\"`}},
		},
		{
			input: "- + = += -= != ==  < > <= >= ! || && . ,",
			expected: []Token{
				{tokenType: TokenMinus, value: "-"},
				{tokenType: TokenPlus, value: "+"},
				{tokenType: TokenEqual, value: "="},
				{tokenType: TokenPlusEquals, value: "+="},
				{tokenType: TokenMinusEquals, value: "-="},
				{tokenType: TokenNotEqual, value: "!="},
				{tokenType: TokenEqualEqual, value: "=="},
				{tokenType: TokenLessThan, value: "<"},
				{tokenType: TokenGreaterThan, value: ">"},
				{tokenType: TokenLessEqual, value: "<="},
				{tokenType: TokenGreaterEqual, value: ">="},
				{tokenType: TokenBang, value: "!"},
				{tokenType: TokenBooleanOr, value: "||"},
				{tokenType: TokenBooleanAnd, value: "&&"},
				{tokenType: TokenDot, value: "."},
				{tokenType: TokenComma, value: ","},
			},
		},
		{
			input: "{[ ]} ()",
			expected: []Token{
				{tokenType: TokenLeftBrace, value: "{"},
				{tokenType: TokenLeftBracket, value: "["},
				{tokenType: TokenRightBracket, value: "]"},
				{tokenType: TokenRightBrace, value: "}"},
				{tokenType: TokenLeftParen, value: "("},
				{tokenType: TokenRightParen, value: ")"},
			},
		},
		{
			input: `fun("foo") {
foo = 12}`,
			expected: []Token{
				{tokenType: TokenIdentifier, value: "fun"},
				{tokenType: TokenLeftParen, value: "("},
				{tokenType: TokenString, value: "\"foo\""},
				{tokenType: TokenRightParen, value: ")"},
				{tokenType: TokenLeftBrace, value: "{"},
				{tokenType: TokenIdentifier, value: "foo"},
				{tokenType: TokenEqual, value: "="},
				{tokenType: TokenInteger, value: "12"},
				{tokenType: TokenRightBrace, value: "}"},
			},
		},
		{
			input: `# Stuff
fun("foo") {  # Things
#Wee
foo = 12 #Zip
}`,
			expected: []Token{
				{tokenType: TokenLineComment, value: "# Stuff"},
				{tokenType: TokenIdentifier, value: "fun"},
				{tokenType: TokenLeftParen, value: "("},
				{tokenType: TokenString, value: "\"foo\""},
				{tokenType: TokenRightParen, value: ")"},
				{tokenType: TokenLeftBrace, value: "{"},
				{tokenType: TokenSuffixComment, value: "# Things"},
				{tokenType: TokenLineComment, value: "#Wee"},
				{tokenType: TokenIdentifier, value: "foo"},
				{tokenType: TokenEqual, value: "="},
				{tokenType: TokenInteger, value: "12"},
				{tokenType: TokenSuffixComment, value: "#Zip"},
				{tokenType: TokenRightBrace, value: "}"},
			},
		},
		{
			// In this test, the comments aren't horizontally aligned, so they're
			// considered separate.
			input: `
fun("foo") {  # A
  # B
}`,
			expected: []Token{
				{tokenType: TokenIdentifier, value: "fun"},
				{tokenType: TokenLeftParen, value: "("},
				{tokenType: TokenString, value: "\"foo\""},
				{tokenType: TokenRightParen, value: ")"},
				{tokenType: TokenLeftBrace, value: "{"},
				{tokenType: TokenSuffixComment, value: "# A"},
				{tokenType: TokenLineComment, value: "# B"},
				{tokenType: TokenRightBrace, value: "}"},
			},
		},
		{
			// In this test, they are, so "B" is a continuation of "A" (another
			// TokenSuffixComment).
			input: `
fun("foo") {  # A
              # B
}`,
			expected: []Token{
				{tokenType: TokenIdentifier, value: "fun"},
				{tokenType: TokenLeftParen, value: "("},
				{tokenType: TokenString, value: "\"foo\""},
				{tokenType: TokenRightParen, value: ")"},
				{tokenType: TokenLeftBrace, value: "{"},
				{tokenType: TokenSuffixComment, value: "# A"},
				{tokenType: TokenSuffixComment, value: "# B"},
				{tokenType: TokenRightBrace, value: "}"},
			},
		},
	} {
		input, err := fs.NewInputFile("/test")
		if err != nil {
			t.Errorf("fs.NewInputFile(\"/test\"): expected nil error, got %v", err)
			continue
		}
		input.SetContents(tc.input)

		got, err := Tokenize(input)
		if err != nil {
			t.Errorf("Tokenize(%q): expected nil error, got %v", tc.input, err)
			continue
		}

		if len(got) != len(tc.expected) {
			t.Errorf("Tokenize(%q) returned %d tokens, expected %d", tc.input, len(got), len(tc.expected))
			continue
		}

		for i := range got {
			if got[i].tokenType != tc.expected[i].tokenType {
				t.Errorf("Tokenize(%q)[%d] invalid tokenType: got %v, want %v", tc.input, i, got[i].tokenType, tc.expected[i].tokenType)
			}
			if got[i].value != tc.expected[i].value {
				t.Errorf("Tokenize(%q)[%d] invalid value: got %q, want %q", tc.input, i, got[i].value, tc.expected[i].value)
			}
		}
	}
}
func TestTokenizerWhitespace(t *testing.T) {
	input, err := fs.NewInputFile("/test")
	if err != nil {
		t.Errorf("fs.NewInputFile(\"/test\"): expected nil error, got %v", err)
	}
	input.SetContents("a\t2\v\"st\tuff\"\f{")

	_, err = TokenizeWithTransform(input, whitespaceTransformMaintainOriginalInput)
	if err == nil {
		t.Errorf("TokenizeWithTransform(_, whitespaceTransformMaintainOriginalInput): expected error, got nil")
	}

	got, err := TokenizeWithTransform(input, whitespaceTransformInvalidToSpace)
	if err != nil {
		t.Errorf("TokenizeWithTransform(_, whitespaceTransformInvalidToSpace): expected nil error, got %v", err)
		return
	}

	expected := []Token{
		{tokenType: TokenIdentifier, value: "a"},
		{tokenType: TokenInteger, value: "2"},
		{tokenType: TokenString, value: "\"st\tuff\""}, // Internal tab should remain.
		{tokenType: TokenLeftBrace, value: "{"},
	}
	if len(got) != len(expected) {
		t.Errorf("TokenizeWithTransform returned %d tokens, expected %d", len(got), len(expected))
		return
	}
	for i := range got {
		if got[i].tokenType != expected[i].tokenType {
			t.Errorf("invalid tokenType[%d]: got %v, want %v", i, got[i].tokenType, expected[i].tokenType)
		}
		if got[i].value != expected[i].value {
			t.Errorf("invalid value[%d]: got %q, want %q", i, got[i].value, expected[i].value)
		}
	}
}
