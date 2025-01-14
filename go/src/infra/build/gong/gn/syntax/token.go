// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package syntax implements GN syntax tokenizer and parser.
package syntax

type TokenType int

const (
	TokenInvalid TokenType = iota
	TokenInteger           // 123
	TokenString            // "blah"
	TokenTrue
	TokenFalse

	// Various operators.
	TokenEqual
	TokenPlus
	TokenMinus
	TokenPlusEquals
	TokenMinusEquals
	TokenEqualEqual
	TokenNotEqual
	TokenLessEqual
	TokenGreaterEqual
	TokenLessThan
	TokenGreaterThan
	TokenBooleanAnd
	TokenBooleanOr
	TokenBang
	TokenDot

	TokenLeftParen
	TokenRightParen
	TokenLeftBracket
	TokenRightBracket
	TokenLeftBrace
	TokenRightBrace

	TokenIf
	TokenElse
	TokenIdentifier          // foo
	TokenComma               // ,
	TokenUnclassifiedComment // #...\n, of unknown style (will be converted to one below)
	TokenLineComment         // #...\n on a line alone.
	TokenSuffixComment       // #...\n on a line following other code.
	TokenBlockComment        // #...\n line comment, but free-standing.

	TokenUnclassifiedOperator

	TokenNumTypes
)

type Token struct {
	tokenType TokenType
	value     string
	location  Location
}

func (t Token) Range() LocationRange {
	return LocationRange{
		begin: t.location,
		end: Location{
			file:         t.location.file,
			lineNumber:   t.location.lineNumber,
			columnNumber: t.location.columnNumber + len(t.value),
		},
	}
}
