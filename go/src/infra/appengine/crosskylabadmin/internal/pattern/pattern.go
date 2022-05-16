// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pattern

import "go.chromium.org/luci/common/errors"

// Matches takes a pattern and a value and returns whether the value matches the pattern.
// If either the pattern or value are empty, or the pattern does not name a valid regular expression, return an error.
func Matches(pattern string, value string) (bool, error) {
	return false, errors.Reason("matches: not yet implemented").Err()
}

// FallbackSentinel is the magical value that signals that we
// successfully determined that no pattern applies to the given input, but that it is otherwise well-formed.
const FallbackSentinel = "*FALLBACK* 818ec5d0-3622-46f6-952b-3f3e228522e7"

// FallbackIndex signals that we successfully determined that no value applies.
const FallbackIndex = -1

// LastMatch takes a list of patterns and returns the name and index of the rightmost pattern
// matching the given value.
func LastMatch(pattern []string, value string) (string, int, error) {
	return "", 0, errors.Reason("last match: not yet implemented").Err()
}
