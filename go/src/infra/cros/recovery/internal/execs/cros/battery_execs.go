// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros/battery"
	"infra/cros/recovery/tlw"
)

// auditBatteryExec confirms that it is able to audit battery info
// and mark the DUT if it needs replacement.
func auditBatteryExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.ResourceName)
	b, err := battery.ReadBatteryInfo(ctx, r)
	if err != nil {
		args.DUT.Battery.State = tlw.HardwareStateUnspecified
		return errors.Annotate(err, "audit battery: dut battery state cannot extracted").Err()
	}
	if err = battery.UpdateBatteryState(ctx, args, b.FullChargeCapacity, b.FullChargeCapacityDesigned); err != nil {
		return errors.Annotate(err, "audit battery exec").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_audit_battery", auditBatteryExec)
}
