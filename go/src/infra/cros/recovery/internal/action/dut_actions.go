// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
)

func pingDUTActionExec(ctx context.Context, in *Input) *Result {
	err := in.TlwAccess.Ping(ctx, in.Dut.Name)
	if err != nil {
		return &Result{
			Status:      StatusFail,
			Explanation: err.Error(),
		}
	}
	return &Result{
		Status: StatusPass,
	}
}

func sshDUTActionExec(ctx context.Context, in *Input) *Result {
	r := in.TlwAccess.Run(ctx, in.Dut.Name, "true")
	if r.ExitCode != 0 {
		return &Result{
			Status:      StatusFail,
			Explanation: "Fail check ssh access",
		}
	}
	return &Result{
		Status: StatusPass,
	}
}

func init() {
	execMap["dut_ping"] = pingDUTActionExec
	execMap["dut_ssh"] = sshDUTActionExec
}
