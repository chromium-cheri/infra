// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/retry"
)

// NOTE: That is just fake execs for local testing during developing.
// TODO(otabek@): Replace with real execs.

func pingServoHostActionExec(ctx context.Context, in *Input) error {
	return retry.LimitTime(2*time.Second, 1*time.Minute, func() error {
		err := in.Access.Ping(ctx, in.DUT.ServoHost.Name, 2)
		return errors.Annotate(err, "ping dut").Err()
	})
}

func sshServoHostActionExec(ctx context.Context, in *Input) error {
	return retry.LimitTime(2*time.Second, 2*time.Minute, func() error {
		if r := in.Access.Run(ctx, in.DUT.ServoHost.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("check ssh access").Err()
		}
		return nil
	})
}

func init() {
	execMap["servo_host_ping"] = pingServoHostActionExec
	execMap["servo_host_ssh"] = sshServoHostActionExec
}
