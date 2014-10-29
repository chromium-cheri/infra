// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package iotools

import (
	"encoding/hex"
	"strings"
)

type LogHexOutput interface {
	Infoln(...interface{})
}

func LogHex(data []byte, o LogHexOutput) {
	dump := hex.Dump(data)
	for _, line := range strings.Split(dump, "\n") {
		o.Infoln(line)
	}
}
