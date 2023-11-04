// Copyright (c) 2023 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"os"

	"go.chromium.org/luci/common/logging"
)

var Logger logging.Logger

var (
	logFailFast bool
	todoCount   int
)

// PIN indicates a pinning violation where this resolution tool is using potentially
// different logic from the pinned tool/script to make a resolution procedure.
//
// This means that the pin for this resolution logic is not recorded in the
// derived Manifest.
func PIN(fmt string, args ...any) {
	Logger.Warningf("PIN - "+fmt, args...)
}

// LEAKY indicates a leaky abstraction or an assumption that crderiveinputs is
// making.
func LEAKY(fmt string, args ...any) {
	Logger.Warningf("LEAKY - "+fmt, args...)
}

// SBOM indicates an area where we may be pulling in more sources than are
// necessary for the actual build.
func SBOM(fmt string, args ...any) {
	Logger.Warningf("SBOM - "+fmt, args...)
}

// TODO indicates that there is some critical dependecy which is being skipped
// because it is not yet implemented.
func TODO(fmt string, args ...any) {
	Logger.Errorf("TODO - "+fmt, args...)
	todoCount++
	if logFailFast {
		Logger.Infof("-fail-fast specified, exiting.")
		os.Exit(1)
	}
}
