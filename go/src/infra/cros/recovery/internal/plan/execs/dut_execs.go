// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package execs

import (
	"context"

	"go.chromium.org/luci/common/errors"
)

// NOTE: That is just fake execs for local testing during developing.
// TODO(otabek@): Replace with real execs.

func pingDUTActionExec(ctx context.Context, in *Input) error {
	return in.Access.Ping(ctx, in.DUT.Name, 3)
}

func sshDUTActionExec(ctx context.Context, in *Input) error {
	if r := in.Access.Run(ctx, in.DUT.Name, "true"); r.ExitCode != 0 {
		return errors.Reason("fail check ssh access").Err()
	}
	return nil
}

func init() {
	execMap["dut_ping"] = pingDUTActionExec
	execMap["dut_ssh"] = sshDUTActionExec
}
