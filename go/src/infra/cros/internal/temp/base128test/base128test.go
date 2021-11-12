// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"unicode/utf8"

	"go.chromium.org/luci/common/data/base128"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Printf("provide an argument\n")
		os.Exit(1)
	}
	bytes, err := hex.DecodeString(args[0])
	if err != nil {
		fmt.Printf("arg %q is not hex: %s\n", args[0], err)
		os.Exit(1)
	}
	str := base128.EncodeToString(bytes)
	if utf8.ValidString(str) {
		fmt.Printf("valid utf-8 %q\n", hex.EncodeToString([]byte(str)))
	} else {
		fmt.Printf("BAD utf-8 %q\n", hex.EncodeToString([]byte(str)))
		b := []byte(str)
		for i, ch := range b {
			if utf8.ValidString(string([]byte{ch})) {
				// do nothing.
			} else {
				fmt.Printf("First bad byte %q position %d", hex.EncodeToString([]byte{ch}), i)
			}
		}
	}
	return
}
