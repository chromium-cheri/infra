// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/adb"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// isAndroidDutAccessibleExec verifies that DUT is accessible through the associated host.
func isAndroidDutAccessibleExec(ctx context.Context, info *execs.ExecInfo) error {
	serialNumber := info.GetAndroid().GetSerialNumber()
	state, err := adb.GetDeviceState(ctx, newRunner(info), info.NewLogger(), serialNumber)
	if err != nil {
		return errors.Annotate(err, "dut is accessible").Err()
	}
	log.Debugf(ctx, "attached DUT serial number: %q, attached DUT state: %q", serialNumber, state)
	if state != "device" {
		return errors.Reason("invalid attached dut %q state: %q", serialNumber, state).Err()
	}
	return nil
}

// isAndroidDutRootedExec verifies that DUT is rooted.
func isAndroidDutRootedExec(ctx context.Context, info *execs.ExecInfo) error {
	serialNumber := info.GetAndroid().GetSerialNumber()
	err := adb.IsDeviceRooted(ctx, newRunner(info), info.NewLogger(), serialNumber)
	if err != nil {
		return errors.Annotate(err, "dut is rooted").Err()
	}
	return nil
}

func init() {
	execs.Register("android_dut_is_accessible", isAndroidDutAccessibleExec)
	execs.Register("android_dut_is_rooted", isAndroidDutRootedExec)
}
