// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package version_cmp

import (
	"regexp"
	"strconv"
)

// numberRegex gets all the numbers in a string
var numberRegex = regexp.MustCompile(`[0-9]+`)

// GEQ Compare the given two version strings and return true if a >= b
// The comparison is done by comparing all the numbers in the string.
//
// Note: This extracts all the numbers in the strings and compares them
// in order. For example comparing shivas/11.2.111-rc4 with shivas/11.3.36
// is done by comparing [11, 2, 111, 4] with [11, 3, 36], first 11 is
// compared to 11, followed by comparing 2 to 3. It stops on the first diff
// in version numbers.
func GEQ(a, b string) bool {
	aVersions := numberRegex.FindAllString(a, -1)
	bVersions := numberRegex.FindAllString(b, -1)
	for idx, bVersion := range bVersions {
		if len(aVersions) > idx {
			aNum, _ := strconv.Atoi(aVersions[idx])
			bNum, _ := strconv.Atoi(bVersion)
			if aNum < bNum {
				// b is bigger
				return false
			}
			if aNum > bNum {
				// a is bigger
				return true
			}
		} else {
			// b has an extra version number
			return false
		}
	}
	return true
}
