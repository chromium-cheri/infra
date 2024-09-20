// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package ninjautil

import (
	"bytes"
	"fmt"
)

func evaluateVar(buf *bytes.Buffer, v *bindingVar) []byte {
	if v == nil {
		return nil
	}
	if len(v.varrefs) > 0 {
		ref := 0
		for i := 0; i < len(v.v); i++ {
			if v.v[i] == '$' {
				i++
				if i == len(v.v) {
					break
				}
				switch v.v[i] {
				case ' ', ':', '$', '\r', '\n':
					buf.WriteByte(v.v[i])
					continue
				}
				if v.v[i] == '{' {
					i = i + 1 + len(v.varrefs[ref].name) + 1
				} else {
					i += len(v.varrefs[ref].name)
				}
				if v.varrefs[ref].value != nil {
					evaluateVar(buf, v.varrefs[ref].value)
				}
				ref++
				continue
			}
			buf.WriteByte(v.v[i])
		}
		return buf.Bytes()
	}
	if v.esc > 0 {
		for i := 0; i < len(v.v); i++ {
			if v.v[i] == '$' {
				continue
			}
			buf.WriteByte(v.v[i])
		}
		return buf.Bytes()
	}
	return v.v
}

func evaluate(scope varBindings, buf *bytes.Buffer, str []byte) ([]byte, error) {
	if bytes.Count(str, []byte{'$'}) == 0 {
		return str, nil
	}
	buf.Reset()
	for i := 0; i < len(str); i++ {
		if str[i] == '$' {
			i++
			if i == len(str) {
				return nil, fmt.Errorf("invalid $-escape? %q", str)
			}
			switch str[i] {
			case ' ', ':', '$', '\r', '\n': // escape
				buf.WriteByte(str[i])
				continue
			}
			var varname []byte
			if str[i] == '{' {
				j := bytes.IndexByte(str[i+1:], '}')
				if j < 0 {
					return nil, fmt.Errorf("unclosed ${ %q", str)
				}
				varname = str[i+1 : i+1+j]
				i = i + 1 + j
			} else if simpleVarnameChar.contains(str[i]) {
				for j := 0; j < len(str[i:]); j++ {
					if !simpleVarnameChar.contains(str[i+j]) {
						varname = str[i : i+j]
						i = i + j - 1
						break
					}
				}

			} else {
				return nil, fmt.Errorf("invalid $-escape? %q", str)
			}
			if scope == nil {
				continue
			}
			v := scope.lookupVar(varname)
			if v != nil {
				evaluateVar(buf, v)
			}
			continue
		}
		buf.WriteByte(str[i])
	}
	return buf.Bytes(), nil
}
