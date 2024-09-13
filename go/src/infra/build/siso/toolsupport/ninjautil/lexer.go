// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
	"sync"
)

// Reference:
// https://github.com/ninja-build/ninja/blob/master/src/lexer.in.cc

type lexer struct {
	fname string
	buf   []byte
	last  int
	pos   int
}

type token struct {
	t tokenType
	s []byte
}

type tokenType int

const (
	tokenTypeUnknown tokenType = iota
	tokenTypeEOF
	tokenTypeNewline
	tokenTypeIndent
	tokenTypePool
	tokenTypeBuild
	tokenTypeRule
	tokenTypeDefault
	tokenTypeEq
	tokenTypeColon
	tokenTypePipe
	tokenTypePipe2
	tokenTypePipeAt
	tokenTypeInclude
	tokenTypeSubninja
	tokenTypeIdent
)

func (t tokenType) String() string {
	switch t {
	case tokenTypeUnknown:
		return "<unknown>"
	case tokenTypeEOF:
		return "<EOF>"
	case tokenTypeNewline:
		return "<Newline>"
	case tokenTypeIndent:
		return "<Indent>"
	case tokenTypePool:
		return "pool"
	case tokenTypeBuild:
		return "build"
	case tokenTypeRule:
		return "rule"
	case tokenTypeDefault:
		return "default"
	case tokenTypeEq:
		return "="
	case tokenTypeColon:
		return ":"
	case tokenTypePipe:
		return "|"
	case tokenTypePipe2:
		return "||"
	case tokenTypePipeAt:
		return "|@"
	case tokenTypeInclude:
		return "include"
	case tokenTypeSubninja:
		return "subninja"
	case tokenTypeIdent:
		return "<ident>"
	default:
		return fmt.Sprintf("<%d>", int(t))
	}
}

func (t token) String() string {
	if t.t == tokenTypeEOF {
		return "<EOF>"
	}
	return string(t.s)
}

type lexerError struct {
	lexer *lexer
	pos   int
	msg   string
}

func (l *lexer) errorf(format string, args ...any) error {
	return lexerError{
		lexer: l,
		pos:   l.pos,
		msg:   fmt.Sprintf(format, args...),
	}
}

func (e lexerError) Error() string {
	return fmt.Sprintf("%s:%d %s", e.lexer.fname, bytes.Count(e.lexer.buf[:e.pos], []byte("\n"))+1, e.msg)
}

func matchComment(buf []byte) int {
	i := 0
	for i < len(buf) && buf[i] == ' ' {
		i++
	}
	if buf[i] != '#' {
		return -1
	}
	i++
	for i < len(buf) && buf[i] != '\n' {
		i++
	}
	if i == len(buf) {
		return i
	}
	if buf[i] == '\n' {
		i++
	}
	return i
}

func matchNewline(buf []byte) int {
	i := 0
	for i < len(buf) && buf[i] == ' ' {
		i++
	}
	if buf[i] == '\r' {
		i++
	}
	if buf[i] == '\n' {
		return i + 1
	}
	return -1
}

func matchIndent(buf []byte) int {
	i := 0
	for i < len(buf) && buf[i] == ' ' {
		i++
	}
	return i
}

type charmap [8]uint32

func (m *charmap) set(ch byte) {
	(*m)[ch>>5] |= 1 << uint(ch&31)
}

func (m *charmap) contains(ch byte) bool {
	return (*m)[ch>>5]&(1<<uint(ch&31)) != 0
}

// [a-zA-Z0-9_.-]
var varnameChar charmap

// [a-zA-Z0-9_-]
var simpleVarnameChar charmap

func init() {
	for ch := byte('a'); ch <= 'z'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	for ch := byte('0'); ch <= '9'; ch++ {
		varnameChar.set(ch)
		simpleVarnameChar.set(ch)
	}
	varnameChar.set('_')
	varnameChar.set('.')
	varnameChar.set('-')
	simpleVarnameChar.set('_')
	simpleVarnameChar.set('-')
}

func matchKeyword(buf, kw []byte) int {
	if !bytes.HasPrefix(buf, kw) {
		return 0
	}
	if len(buf) == len(kw) {
		return len(buf)
	}
	// Not a keyword if followed by varnameChar.
	if varnameChar.contains(buf[len(kw)]) {
		return 0
	}
	return len(kw)
}

func matchVarname(buf []byte) int {
	n := len(buf)
	for i := 0; i < n; i++ {
		if !varnameChar.contains(buf[i]) {
			return i
		}
	}
	return n
}

func (l *lexer) eatWhitespace() {
	for {
		if len(l.buf[l.pos:]) == 0 {
			return
		}
		for l.pos < len(l.buf) && l.buf[l.pos] == ' ' {
			l.pos++
		}
		cur := l.buf[l.pos:]
		if len(cur) == 0 {
			return
		}
		if bytes.HasPrefix(cur, []byte("$\r\n")) {
			l.pos += 3
			continue
		}
		if bytes.HasPrefix(cur, []byte("$\n")) {
			l.pos += 2
			continue
		}
		return
	}
}

func (l *lexer) Next() (token, error) {
	var t token
	var s int
loop:
	for {
		s = l.pos
		cur := l.buf[l.pos:]
		if len(cur) == 0 {
			return token{t: tokenTypeEOF}, nil
		}
		if i := matchComment(cur); i > 0 {
			l.pos += i
			continue
		}
		if i := matchNewline(cur); i > 0 {
			t = token{t: tokenTypeNewline, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchIndent(cur); i > 0 {
			t = token{t: tokenTypeIndent, s: cur[:i]}
			l.pos += i
			break loop
		}
		// TODO(b/254182269): Consider defining these known keywords.
		if i := matchKeyword(cur, []byte("build")); i > 0 {
			t = token{t: tokenTypeBuild, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchKeyword(cur, []byte("pool")); i > 0 {
			t = token{t: tokenTypePool, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchKeyword(cur, []byte("rule")); i > 0 {
			t = token{t: tokenTypeRule, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchKeyword(cur, []byte("default")); i > 0 {
			t = token{t: tokenTypeDefault, s: cur[:i]}
			l.pos += i
			break loop
		}
		if bytes.HasPrefix(cur, []byte("=")) {
			t = token{t: tokenTypeEq, s: cur[:len("=")]}
			l.pos += len("=")
			break loop
		}
		if bytes.HasPrefix(cur, []byte(":")) {
			t = token{t: tokenTypeColon, s: cur[:len(":")]}
			l.pos += len(":")
			break loop
		}
		if bytes.HasPrefix(cur, []byte("||")) {
			t = token{t: tokenTypePipe2, s: cur[:len("||")]}
			l.pos += len("||")
			break loop
		}
		if bytes.HasPrefix(cur, []byte("|@")) {
			t = token{t: tokenTypePipeAt, s: cur[:len("|@")]}
			l.pos += len("|@")
			break loop
		}
		if bytes.HasPrefix(cur, []byte("|")) {
			t = token{t: tokenTypePipe, s: cur[:len("|")]}
			l.pos += len("|")
			break loop
		}
		if i := matchKeyword(cur, []byte("include")); i > 0 {
			t = token{t: tokenTypeInclude, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchKeyword(cur, []byte("subninja")); i > 0 {
			t = token{t: tokenTypeSubninja, s: cur[:i]}
			l.pos += i
			break loop
		}
		if i := matchVarname(cur); i > 0 {
			t = token{t: tokenTypeIdent, s: cur[:i]}
			l.pos += i
			break loop
		}
		return token{t: tokenTypeUnknown}, l.errorf("unknown token")
	}
	l.last = s
	switch t.t {
	case tokenTypeNewline, tokenTypeEOF:
	default:
		l.eatWhitespace()
	}
	return t, nil
}

func (l *lexer) Back() {
	l.pos = l.last
}

// Peek returns true if the next token matches the given token,
// without advancing the current position.
func (l *lexer) Peek(t tokenType) bool {
	next, err := l.Next()
	if err != nil {
		return false
	}
	if next.t == t {
		return true
	}
	l.Back()
	return false
}

func (l *lexer) Ident() (token, error) {
	var t token
	s := l.pos
	cur := l.buf[l.pos:]
	if len(cur) == 0 {
		t = token{t: tokenTypeEOF}
		return t, l.errorf("EOF")
	}
	if i := matchVarname(cur); i > 0 {
		t = token{t: tokenTypeIdent, s: cur[:i]}
		l.pos += i
		l.last = s
		l.eatWhitespace()
		return t, nil
	}
	return t, l.errorf("not ident name")
}

func (l *lexer) Path() (EvalString, error) {
	return l.evalString(true)
}

func (l *lexer) VarValue() (EvalString, error) {
	return l.evalString(false)
}

var nonLiteralChar charmap

func init() {
	for _, ch := range []byte("$ :\r\n|\000") {
		nonLiteralChar.set(ch)
	}
}

func matchLiteral(buf []byte) int {
	for i, ch := range buf {
		if nonLiteralChar.contains(ch) {
			return i
		}
	}
	return len(buf)
}

func matchVarref(buf []byte) (n int, simple, ok bool) {
	if len(buf) == 0 {
		return 0, false, false
	}
	if buf[0] != '$' {
		return 0, false, false
	}
	if len(buf) == 1 {
		return 0, false, false
	}
	if buf[1] == ':' {
		return 2, false, false
	}
	i := 1
	simple = buf[1] != '{'
	if !simple {
		i++
	}
	for ; i < len(buf); i++ {
		c := buf[i]
		if simpleVarnameChar.contains(c) {
			continue
		}
		if !simple {
			if c == '.' {
				continue
			}
			if c == '}' {
				return i + 1, false, true
			}
			return 0, false, false
		}
		return i, true, true
	}
	return len(buf), simple, false

}

var esbufPool = sync.Pool{
	New: func() any {
		return &EvalString{
			s: make([]tokenStr, 0, 32),
		}
	},
}

func (l *lexer) evalString(path bool) (EvalString, error) {
	esbuf := *(esbufPool.Get().(*EvalString))
	defer func() {
		esbufPool.Put(&esbuf)
	}()
	esbuf.s = esbuf.s[:0]
	var s int
loop:
	// TODO(b/267409605): Add test coverage for path=true.
	for {
		s = l.pos
		cur := l.buf[l.pos:]
		if len(cur) == 0 {
			return EvalString{}, l.errorf("unexpected EOF")
		}
		if i := matchLiteral(cur); i > 0 {
			esbuf.addLiteral(cur[:i])
			l.pos += i
			continue
		}
		if bytes.HasPrefix(cur, []byte("\r\n")) {
			if !path {
				l.pos += len("\r\n")
			}
			break loop
		}
		if cur[0] == '\n' {
			if !path {
				l.pos++
			}
			break loop
		}
		// TODO(b/267409605): Ensure all cases have test coverage.
		switch cur[0] {
		case ' ', ':', '|':
			if !path {
				esbuf.addLiteral(cur[:1])
				l.pos++
				continue
			}
			break loop
		}
		if bytes.HasPrefix(cur, []byte("$$")) {
			esbuf.addLiteral(cur[1:2])
			l.pos += 2
			continue
		}
		if bytes.HasPrefix(cur, []byte("$ ")) {
			esbuf.addLiteral(cur[1:2])
			l.pos += 2
			continue
		}
		if bytes.HasPrefix(cur, []byte("$\r\n")) {
			l.pos += 3
			for l.pos < len(l.buf) && l.buf[l.pos] == ' ' {
				l.pos++
			}
			continue
		}
		if bytes.HasPrefix(cur, []byte("$\n")) {
			l.pos += 2
			for l.pos < len(l.buf) && l.buf[l.pos] == ' ' {
				l.pos++
			}
			continue
		}
		if bytes.HasPrefix(cur, []byte("$:")) {
			esbuf.addLiteral(cur[1:2])
			l.pos += 2
			continue
		}
		if i, simple, ok := matchVarref(cur); ok {
			if simple {
				esbuf.addVar(cur[1:i])
			} else {
				esbuf.addVar(cur[2 : i-1])
			}
			l.pos += i
			continue
		}
		if cur[0] == '$' {
			return EvalString{}, l.errorf("bad $-escape")
		}
		return EvalString{}, l.errorf("lexing error")
	}
	l.last = s
	if path {
		l.eatWhitespace()
	}
	e := EvalString{
		s: make([]tokenStr, len(esbuf.s)),
	}
	copy(e.s, esbuf.s)
	return e, nil
}
