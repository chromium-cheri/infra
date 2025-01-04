// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package mh contains functions to work with mobileharness.
package mh

import (
	"os"
)

// Path to ADB CLI in MH container.
const ADBPath = "/usr/local/google/mobileharness/ate/adb"

var isMHContainerCache = ""

// IsMH tells if execution is in MH container.
func IsMH() bool {
	if isMHContainerCache == "" {
		if _, err := os.Stat(ADBPath); err == nil {
			isMHContainerCache = "yes"
		} else {
			isMHContainerCache = "no"
		}
	}
	return isMHContainerCache == "yes"
}
