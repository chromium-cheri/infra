// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"fmt"
	"regexp"
	"strconv"
)

// capture groups:
// release, tip, branch, branchbranch
var crosVersionPattern *regexp.Regexp = regexp.MustCompile(`\AR(?P<release>[0-9]+)-(?P<tip>[0-9]+)\.(?P<branch>[0-9]+)\.(?P<branchbranch>[0-9]+)\z`)

// capture groups:
// platform, release, tip, branch, branchbranch
var firmwareVersionPattern *regexp.Regexp = regexp.MustCompile(`\A(?P<platform>[A-Za-z0-9_]+)-firmware/R(?P<release>[0-9]+)-(?P<tip>[0-9]+)\.(?P<branch>[0-9]+)\.(?P<branchbranch>[0-9]+)\z`)

// capture groups:
// company, platform, tip, branch, branchbranch
var rwFirmwareVersionPattern *regexp.Regexp = regexp.MustCompile(`\A(?P<company>[A-Za-z0-9\-]+)_(?P<platform>[A-Za-z0-9_\-]+)\.(?P<tip>[0-9]+)\.(?P<branch>[0-9]+)\.(?P<branchbranch>[0-9]+)\z`)

func findMatchMap(r *regexp.Regexp, s string) (map[string]string, error) {
	if r == nil {
		return nil, fmt.Errorf("*regexp cannot be nil")
	}
	out := make(map[string]string)
	matchNames := r.SubexpNames()
	matchValues := r.FindStringSubmatch(s)
	if len(matchNames) != len(matchValues) {
		return nil, fmt.Errorf("mismatch between len(matchNames) (%d) and len(matchValues) (%d)", len(matchNames), len(matchValues))
	}
	for i, name := range matchNames {
		out[name] = matchValues[i]
	}
	return out, nil
}

func parseInt32(s string) (int32, error) {
	i64, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0, err
	}
	return int32(i64), nil
}

func extractInt32(m map[string]string, k string) (int32, error) {
	if value, ok := m[k]; ok {
		if value == "" {
			return 0, fmt.Errorf("%s cannot be empty", k)
		}
		return parseInt32(value)
	}
	return 0, fmt.Errorf("key %s must be present", k)
}

func extractString(m map[string]string, k string) (string, error) {
	if value, ok := m[k]; ok {
		return value, nil
	}
	return "", fmt.Errorf("key %s must be present", k)
}
