// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package sortwrapper

import (
	"sort"
)

// DoAndUniq sorts a string slice and remove duplicates.
func DoAndUniq(s []string) []string {
	sort.Strings(s)
	l := len(s)
	if l < 2 {
		return s
	}
	p := 0
	for i := 1; i < l; i++ {
		if s[p] < s[i] {
			p++
			if p != i {
				s[p], s[i] = s[i], s[p]
			}
		}
	}
	return s[:p+1]
}
