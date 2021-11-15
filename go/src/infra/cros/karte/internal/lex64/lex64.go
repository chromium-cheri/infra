// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lex64

import (
	"bytes"
	"encoding/base64"
	"io"
	"strings"
)

// The alphabet consists of the alphanumeric characters and = and _.
// The character '-' precedes all of these characters.
const alphabet = "0123456789=ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"

// Use '-' as padding. It appears before alphabet.
var lex64 = base64.NewEncoding(alphabet).WithPadding('-')

// Encode takes an array of bytes and converts it to a UTF-8 string encoded in lexicographic base64.
func Encode(src []byte) (string, error) {
	buf := new(bytes.Buffer)
	encoder := base64.NewEncoder(lex64, buf)
	_, err := encoder.Write(src)
	if err != nil {
		return "", err
	}
	if err := encoder.Close(); err != nil {
		return "", err
	}
	return string(buf.Bytes()), nil
}

// Decode takes a lexicographic base64 string and converts it to an array of bytes.
func Decode(encoded string) ([]byte, error) {
	output := make([]byte, lex64.DecodedLen(len(encoded)))
	decoder := base64.NewDecoder(lex64, strings.NewReader(encoded))
	n, err := decoder.Read(output)
	if err != nil && err != io.EOF {
		return nil, err
	}
	out := output[:n]
	return out, nil
}
