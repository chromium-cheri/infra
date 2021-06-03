// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package action

import (
	"context"
)

func pingServoHostActionExec(ctx context.Context, in *Input) *Result {
	err := in.TlwAccess.Ping(ctx, in.Dut.ServoHost.Name)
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

func sshServoHostActionExec(ctx context.Context, in *Input) *Result {
	r := in.TlwAccess.Run(ctx, in.Dut.ServoHost.Name, "true")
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
	execMap["servo_host_ping"] = pingServoHostActionExec
	execMap["servo_host_ssh"] = sshServoHostActionExec
}
