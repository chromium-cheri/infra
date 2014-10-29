// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"bytes"
	"unicode/utf8"
)

var (
	INITIAL_STRING_CAPACITY int = 16
)

type LexerContext struct {
	Value string
	Index int
	Delim rune
}

func (l *LexerContext) NextToken() Token {
	buf := new(bytes.Buffer)

	var index int
	escaped := false
	quoted := false

LOOP:
	for _, c := range l.Value[l.Index:] {
		index += utf8.RuneLen(c)

		if escaped {
			escaped = false
			buf.WriteRune(c)
			continue
		}

		switch c {
		case '\\':
			escaped = true

		case '"':
			quoted = !quoted

		case l.Delim:
			if quoted {
				buf.WriteRune(c)
			} else {
				break LOOP
			}

		default:
			buf.WriteRune(c)
		}
	}

	l.Index += index
	return Token(buf.Bytes())
}

func Lexer(value string, delim rune) *LexerContext {
	return &LexerContext{
		Value: value,
		Index: 0,
		Delim: delim,
	}
}

func (l *LexerContext) Finished() bool {
	return l.Index == len(l.Value)
}

func (l *LexerContext) Split() []Token {
	result := make([]Token, 0, INITIAL_STRING_CAPACITY)
	for !l.Finished() {
		result = append(result, l.NextToken())
	}
	return result
}
