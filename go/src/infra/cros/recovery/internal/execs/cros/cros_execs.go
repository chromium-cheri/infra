// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/retry"
)

const (
	// defaultAttemptCount tells default count of retries.
	defaultAttemptCount = 3
	// Deafult reboot command for ChromeOS devices.
	rebootCommand = `sync & sleep 5;
reboot & sleep 60;
reboot -f & sleep 10;
reboot -nf & sleep 10;
telinit 6`
)

// pingCrosDUTActionExec performs ping action to the ChromeOS DUT.
func pingCrosDUTActionExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.LimitCount(ctx, defaultAttemptCount, time.Second, func() error {
		return args.Access.Ping(ctx, args.DUT.Name, 2)
	}, "cros dut ping")
}

// sshCrosDUTActionExec performs ssh present verification for ChromeOS DUT.
func sshCrosDUTActionExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.LimitCount(ctx, defaultAttemptCount, time.Second, func() error {
		if r := args.Access.Run(ctx, args.DUT.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("cros dut ssh access, code: %d, %s", r.ExitCode, r.Stderr).Err()
		}
		return nil
	}, "cros dut ssh access")
}

// rebootExec reboots the cros DUT.
func rebootExec(ctx context.Context, args *execs.RunArgs) error {
	if r := args.Access.Run(ctx, args.DUT.Name, rebootCommand); r.ExitCode != 0 {
		return errors.Reason("cros reboot: failed. Exit:%d, %s", r.ExitCode, r.Stderr).Err()
	}
	return nil
}

func init() {
	execs.Register("cros_ping", pingCrosDUTActionExec)
	execs.Register("cros_ssh", sshCrosDUTActionExec)
	execs.Register("cros_reboot", rebootExec)
}
