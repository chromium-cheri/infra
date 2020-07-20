// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// +build !linux

// Package osutil contains high-level utility functions for operating system
// functionality.
package osutil

import (
	"context"
	"os/exec"
)

// RunWithAbort runs an exec.Cmd with context cancellation/aborting.
// The command will have been waited for when this function returns.
//
// This function returns an error if the command failed to start.
// This function always returns a valid RunResult, even in case of errors.
func runWithAbortImpl(ctx context.Context, cmd *exec.Cmd) (RunResult, error) {
	panic("not implemented for non-linux OSs")
}
