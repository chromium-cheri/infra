// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main implements the cros-dut for interfacing with the DUT.
package main

import (
	"context"
	"os"

	"go.chromium.org/chromiumos/test/execution/cmd/cros-test"
)

func main() {
	os.Exit(mainInternal(context.Background()))
}
