// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/tlw"
)

// NOTE: That is just fake execs for local testing during developing.
// TODO(otabek@): Replace with real execs.

func pingServoHostActionExec(ctx context.Context, in *Input) error {
	return retry.LimitCount(3, 1*time.Second, func() error {
		err := in.Access.Ping(ctx, in.DUT.ServoHost.Name, 2)
		return errors.Annotate(err, "ping dut").Err()
	})
}

func sshServoHostActionExec(ctx context.Context, in *Input) error {
	return retry.LimitCount(3, 1*time.Second, func() error {
		if r := in.Access.Run(ctx, in.DUT.ServoHost.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("check ssh access").Err()
		}
		return nil
	})
}

func servodInitActionExec(ctx context.Context, in *Input) error {
	req := &tlw.InitServodRequest{
		Resource: in.DUT.Name,
		Options:  defaultServodOptions,
	}
	if err := in.Access.InitServod(ctx, req); err != nil {
		return errors.Annotate(err, "init servod").Err()
	}
	return nil
}

func servodStopActionExec(ctx context.Context, in *Input) error {
	if err := in.Access.StopServod(ctx, in.DUT.Name); err != nil {
		return errors.Annotate(err, "stop servod").Err()
	}
	return nil
}

func init() {
	execMap["servo_host_ping"] = pingServoHostActionExec
	execMap["servo_host_ssh"] = sshServoHostActionExec
	execMap["servo_host_servod_init"] = servodInitActionExec
	execMap["servo_host_servod_stop"] = servodStopActionExec
}
