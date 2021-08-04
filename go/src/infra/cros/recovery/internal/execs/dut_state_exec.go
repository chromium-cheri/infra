// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
)

// dutStateReadyActionExec sets dut-state as ready.
func dutStateReadyActionExec(ctx context.Context, args *RunArgs) error {
	// TODO(otabek@): Add implementation
	return nil
}

// dutStateRepairFailedActionExec sets dut-state as repair_failed.
func dutStateRepairFailedActionExec(ctx context.Context, args *RunArgs) error {
	// TODO(otabek@): Add implementation
	return nil
}

func init() {
	execMap["dut_state_ready"] = dutStateReadyActionExec
	execMap["dut_state_repair_failed"] = dutStateRepairFailedActionExec
}
