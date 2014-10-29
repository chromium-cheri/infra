// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package logging

import (
	"encoding/hex"
	"strings"

	"github.com/golang/glog"
)

func LogHex(data []byte) {
	dump := hex.Dump(data)
	for _, line := range strings.Split(dump, "\n") {
		glog.Infoln(line)
	}
}
