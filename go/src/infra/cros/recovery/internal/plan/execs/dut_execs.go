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

func pingDUTActionExec(ctx context.Context, in *Input) error {
	return retry.LimitTime(2*time.Second, 1*time.Minute, func() error {
		err := in.Access.Ping(ctx, in.DUT.Name, 2)
		return errors.Annotate(err, "ping dut").Err()
	})
}

func sshDUTActionExec(ctx context.Context, in *Input) error {
	return retry.LimitTime(2*time.Second, 2*time.Minute, func() error {
		if r := in.Access.Run(ctx, in.DUT.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("check ssh access").Err()
		}
		return nil
	})
}

func init() {
	execMap["dut_ping"] = pingDUTActionExec
	execMap["dut_ssh"] = sshDUTActionExec
}
