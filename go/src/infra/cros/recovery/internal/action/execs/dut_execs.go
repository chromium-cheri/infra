// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"

	"infra/cros/recovery/tlw"
)

func pingDUTActionExec(ctx context.Context, in *Input) *Result {
	err := in.Access.Ping(ctx, &tlw.PingRequest{
		Resource: in.DUT.Name,
		Count:    3,
	})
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
	r := in.Access.Run(ctx, in.DUT.Name, "true")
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
