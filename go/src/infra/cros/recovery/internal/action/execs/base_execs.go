// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"

	"infra/cros/recovery/tlw"
)

// samplePassActionExec provides example to run action which always pass.
func samplePassActionExec(ctx context.Context, dut *tlw.Dut, access tlw.Access) *Result {
	return &Result{
		Status:      StatusPass,
		Explanation: "Passed",
	}
}

// sampleFailActionExec provides example to run action which always fail.
func sampleFailActionExec(ctx context.Context, dut *tlw.Dut, access tlw.Access) *Result {
	return &Result{
		Status:      StatusFail,
		Explanation: "Failed",
	}
}

func init() {
	execMap["sample_pass"] = samplePassActionExec
	execMap["sample_fail"] = sampleFailActionExec
}
