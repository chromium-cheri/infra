// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Command luciexe implements the cros_test_platform build logic.
//
// This is a luciexe binary as defined at
// https://godoc.org/go.chromium.org/luci/luciexe
//
// This binary is intended to slowly replace all the sub-commands of the
// cros_test_platform binary, eventually replacing the cros_test_platform
// recipe and Go binary.
package main

import (
	"context"
	"infra/cmd/cros_test_platform/internal/execution"

	"go.chromium.org/luci/luciexe/exe"

	bbpb "go.chromium.org/luci/buildbucket/proto"
)

func main() {
	// At the moment, this binary replaces only the skylab-execute step
	// of cros_test_platform.
	//
	// All errors in skylab-execute step are interpreted as infrastructure
	// failures by the recipe.
	// Test failures and user errors are reported in other recipe steps.
	//
	// Thus,
	// [1] All errors from this binary are tagged as INFRA_FAILURE
	// [2] Non-INFRA_FAILUREs are suppressed.
	exe.Run(func(ctx context.Context, input *bbpb.Build, userArgs []string, send exe.BuildSender) error {
		execution.NewRunner()
		return nil // nil error indicates successful build.
	})
}
