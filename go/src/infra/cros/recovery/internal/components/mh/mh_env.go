// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package mh contains functions to work with mobileharness.
package mh

import (
	"os"
)

// Path to ADB CLI in MH container.
const ADBPath = "/usr/local/google/mobileharness/ate/adb"

func IsMH() bool {
	if _, err := os.Stat(ADBPath); err == nil {
		return true
	}
	return false
}
