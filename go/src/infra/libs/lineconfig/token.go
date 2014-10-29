// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"strings"
)

type Token string

func (t Token) Split() (name, value string) {
	split := strings.SplitN(string(t), "=", 2)
	switch len(split) {
	case 1:
		name = split[0]

	case 2:
		name, value = split[0], split[1]
	}

	return name, value
}
