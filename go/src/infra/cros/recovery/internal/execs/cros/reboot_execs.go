// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	// The flag-file indicates the host should not to be rebooted.
	noRebootFlagFile = "/tmp/no_reboot"
)

// isUpMoreHoursExec verify that host is up for more than 6 hours.
func isUpMoreHoursExec(ctx context.Context, args *execs.RunArgs) error {
	dur, err := uptime(ctx, args.ResourceName, args)
	if err != nil {
		return errors.Annotate(err, "is up more 6 hours").Err()
	}
	h := dur.Hours()
	if h < 6 {
		return errors.Reason("is up more 6 hours: only %s is up", dur).Err()
	}
	return nil
}

// hasNoRebootRequestExec  checks presence of no-reboot request flag on the host.
func hasNoRebootRequestExec(ctx context.Context, args *execs.RunArgs) error {
	cmd := fmt.Sprintf("find %s", noRebootFlagFile)
	r := args.Access.Run(ctx, args.ResourceName, cmd)
	if r.ExitCode != 0 {
		return errors.Reason("has no-reboot request: finished with code: %d, error: %s", r.ExitCode, r.Stderr).Err()
	}
	log.Debug(ctx, "No-reboot request file found.")
	return nil
}

func init() {
	execs.Register("cros_is_up_6_hours", isUpMoreHoursExec)
	execs.Register("cros_has_noreboot_request", hasNoRebootRequestExec)
}
