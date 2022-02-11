// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// dutRebootRepairExec repairs a DUT by clearing the dev mode and then
// rebooting it.
func dutRebootRepairExec(ctx context.Context, info *execs.ExecInfo) error {
	// first, clear the dev mode on the DUT
	defaultTimeout := 60 * time.Minute
	run := info.NewRunner(info.RunArgs.DUT.Name)
	_, err := run(ctx, defaultTimeout, "/usr/share/vboot/bin/set_gbb_flags.sh 0")
	if execs.NoExitStatusErrorInternal.In(err) {
		log.Debug(ctx, "Client exit as device rebooted while executing %q: %s", "set_gbb_flags.sh", err)
	} else if err != nil {
		return errors.Annotate(err, "dut reboot repair").Err()
	}
	_, err = run(ctx, defaultTimeout, "crossystem disable_dev_request=1")
	if execs.NoExitStatusErrorInternal.In(err) {
		log.Debug(ctx, "Client exit as device rebooted: while setting %q: %s", "crossystem disable_dev_request", err)
	} else if err != nil {
		return errors.Annotate(err, "dut reboot repair").Err()
	}
	// then, reboot the DUT.
	_, err = run(ctx, defaultTimeout, fmt.Sprintf("sleep 1; reboot & sleep %d; reboot -f", 10))
	if execs.NoExitStatusErrorInternal.In(err) {
		log.Debug(ctx, "Client exit as device rebooted: while rebooting %s", err)
	} else if err != nil {
		return errors.Annotate(err, "dut reboot repair").Err()
	}
	return nil
}

func init() {
	execs.Register("dut_reboot_repair", dutRebootRepairExec)
}
