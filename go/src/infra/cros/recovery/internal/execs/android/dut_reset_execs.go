// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/adb"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/retry"
)

// resetAndroidDutExec resets DUT.
func resetAndroidDutExec(ctx context.Context, info *execs.ExecInfo) error {
	serialNumber := info.GetAndroid().GetSerialNumber()
	err := adb.EnableDeviceTestHarnessMode(ctx, newRunner(info), info.NewLogger(), serialNumber)
	if err != nil {
		return errors.Annotate(err, "dut reset").Err()
	}
	return nil
}

// waitTillAndroidDutOfflineExec waits till DUT disconnects from associated host.
func waitTillAndroidDutOfflineExec(ctx context.Context, info *execs.ExecInfo) error {
	serialNumber := info.GetAndroid().GetSerialNumber()
	argsMap := info.GetActionArgs(ctx)
	retryCount := argsMap.AsInt(ctx, "retry_count", 10)
	waitInRetry := argsMap.AsDuration(ctx, "wait_in_retry", 1, time.Second)
	log.Debugf(ctx, "Waiting till attached device %q offline: retry_count=%d, wait_in_retry=%s", serialNumber, retryCount, waitInRetry)
	return retry.LimitCount(ctx, retryCount, waitInRetry, func() error {
		if isAndroidDutAccessibleExec(ctx, info) == nil {
			return errors.Reason("wait for offline dut failed: %q.", serialNumber).Err()
		}
		return nil
	}, "attached DUT offline")
}

// waitTillAndroidDutOnlineExec waits till DUT online.
func waitTillAndroidDutOnlineExec(ctx context.Context, info *execs.ExecInfo) error {
	serialNumber := info.GetAndroid().GetSerialNumber()
	err := adb.WaitForDevice(ctx, newRunner(info), info.NewLogger(), serialNumber)
	if err != nil {
		return errors.Annotate(err, "wait for online dut").Err()
	}
	return nil
}

func init() {
	execs.Register("android_dut_reset", resetAndroidDutExec)
	execs.Register("android_wait_for_offline_dut", waitTillAndroidDutOfflineExec)
	execs.Register("android_wait_for_online_dut", waitTillAndroidDutOnlineExec)
}
