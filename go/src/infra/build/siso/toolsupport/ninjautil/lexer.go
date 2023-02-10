// Copyright 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
)

type lexer struct {
	fname string
	buf   []byte
	last  int
	pos   int
}

type token interface{ token() }

type tokenString []byte

func (t tokenString) String() string { return string(t) }
func (tokenString) token()           {}

type tokenNewline struct{ tokenString }
type tokenIndent struct{ tokenString }
type tokenPool struct{ tokenString }
type tokenBuild struct{ tokenString }
type tokenRule struct{ tokenString }
type tokenDefault struct{ tokenString }
type tokenEq struct{ tokenString }
type tokenColon struct{ tokenString }
type tokenPipe2 struct{ tokenString }
type tokenPipe struct{ tokenString }
type tokenInclude struct{ tokenString }
type tokenSubninja struct{ tokenString }
type tokenIdent struct{ tokenString }

type tokenEOF struct{}

func (tokenEOF) token()         {}
func (tokenEOF) String() string { return "<EOF>" }

type lexerError struct {
	lexer *lexer
	pos   int
	msg   string
}

func (l *lexer) errorf(format string, args ...interface{}) error {
	return lexerError{
		lexer: l,
		pos:   l.pos,
		msg:   fmt.Sprintf(format, args...),
	}
}

func (e lexerError) Error() string {
	return fmt.Sprintf("%s:%d %s", e.lexer.fname, bytes.Count(e.lexer.buf[:e.pos], []byte("\n"))+1, e.msg)
}
