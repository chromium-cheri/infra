// Copyright 2023 The Chromium OS Authors.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cache

import (
	"regexp"
)

// HttpResponseCode extracts the HTTP Response Code from a string.
func HttpResponseCode(stdErrStr string) string {
	var httpResponseCode string
	re := regexp.MustCompile("(returned error: )([0-9]*)")
	matchParts := re.FindAllStringSubmatch(stdErrStr, -1)
	if len(matchParts) == 1 {
		httpResponseCode = matchParts[0][2]
	}
	return httpResponseCode
}
