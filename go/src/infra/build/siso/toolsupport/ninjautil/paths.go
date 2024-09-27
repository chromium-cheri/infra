// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"context"
	"fmt"
)

// pathParser is a parser for path lists.
type pathParser struct {
	buf []byte
	pos int

	// put charmap locally
	nonLiteralChar charmap
	whitespaceChar charmap
}

// newPathParser returns new path parser on buf.
func newPathParser(buf []byte) *pathParser {
	return &pathParser{
		buf:            buf,
		nonLiteralChar: nonLiteralChar,
		whitespaceChar: whitespaceChar,
	}
}

// ident returns a next identifier.
func (p *pathParser) ident() ([]byte, error) {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if len(p.buf[p.pos:]) == 0 {
		return nil, fmt.Errorf("no ident")
	}
	buf := p.buf[p.pos:]
	e := skipBytesAny(buf, varnameChar)
	p.pos += e
	return buf[:e], nil
}

// pathList parses path lists, appends paths in pl, and returns number of parsed paths.
func (p *pathParser) pathList(ctx context.Context, pl []evalString) ([]evalString, int, error) {
	n := 0
	for {
		path, err := p.path(ctx)
		if err != nil {
			return pl, n, err
		}
		if len(path.v) == 0 {
			break
		}
		pl = append(pl, path)
		n++
	}
	return pl, n, nil
}

// path parses a path.
func (p *pathParser) path(ctx context.Context) (evalString, error) {
	var path evalString
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if len(p.buf[p.pos:]) == 0 {
		return path, nil
	}
	buf := p.buf[p.pos:]
	i = 0
	for {
		n := indexBytesAny(buf[i:], p.nonLiteralChar)
		if i+n == len(buf) {
			p.pos += len(buf)
			path.v = buf
			return path, nil
		}
		if buf[i+n] == '$' {
			if bytes.HasPrefix(buf[i+n+1:], []byte("\r\n")) ||
				bytes.HasPrefix(buf[i+n+1:], []byte("\n")) {
				// $\n or $\r\n will be treated as whitespace.
				p.pos += i + n
				path.v = buf[:i+n]
				return path, nil
			}
			// escaped, or varref.
			i += n + 2
			path.esc++
			continue
		}
		p.pos += i + n
		path.v = buf[:i+n]
		return path, nil
	}
}

// colon checks if next is ":".
func (p *pathParser) colon() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != ':' {
		return false
	}
	p.pos++
	return true
}

// pipe checks if next is "|".
func (p *pathParser) pipe() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		p.pos++
		return true
	}
	switch p.buf[p.pos+1] {
	case '|': // ||
		return false
	case '@': // |@
		return false
	}
	p.pos++
	return true
}

// pipe2 checks if next is "||".
func (p *pathParser) pipe2() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		return false
	}
	switch p.buf[p.pos+1] {
	case '|':
		p.pos += 2
		return true
	}
	return false
}

// pipeAt checks if next is "|@".
func (p *pathParser) pipeAt() bool {
	i := skipSpaces(p.buf, p.pos, p.whitespaceChar)
	p.pos += i
	if p.pos == len(p.buf) {
		return false
	}
	if p.buf[p.pos] != '|' {
		return false
	}
	if p.pos+1 == len(p.buf) {
		return false
	}
	switch p.buf[p.pos+1] {
	case '@':
		p.pos += 2
		return true
	}
	return false
}
