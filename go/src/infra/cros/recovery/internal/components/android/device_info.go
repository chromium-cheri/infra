// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/logger"
)

const (
	adbGetStateCmd       = "adb -s %s get-state"
	adbGetDevPathCmd     = "adb -s %s get-devpath"
	adbIsDeviceRootedCmd = "adb -s %s shell su root1 whoami>/dev/null 2>&1; echo $?"
)

// GetDeviceState reads device state (offline | bootloader | device).
func GetDeviceState(ctx context.Context, run components.Runner, log logger.Logger, serialNumber string) (string, error) {
	cmd := fmt.Sprintf(adbGetStateCmd, serialNumber)
	state, err := run(ctx, time.Minute, cmd)
	if err != nil {
		return "", errors.Annotate(err, "get attached device state").Err()
	}
	log.Debugf("attached device state: %q", state)
	return state, nil
}

// GetDevicePath reads device path.
func GetDevicePath(ctx context.Context, run components.Runner, log logger.Logger, serialNumber string) (string, error) {
	cmd := fmt.Sprintf(adbGetDevPathCmd, serialNumber)
	path, err := run(ctx, time.Minute, cmd)
	if err != nil {
		return "", errors.Annotate(err, "get attached device path").Err()
	}
	log.Debugf("attached device path: %q", path)
	return path, nil
}

// IsDeviceRooted validates whether device is rooted.
func IsDeviceRooted(ctx context.Context, run components.Runner, log logger.Logger, serialNumber string) error {
	cmd := fmt.Sprintf(adbIsDeviceRootedCmd, serialNumber)
	output, err := run(ctx, time.Minute, cmd)
	if err != nil {
		return errors.Annotate(err, "attached device root check").Err()
	}
	if strings.TrimSpace(output) != "0" {
		return errors.Reason("attached device %q is not rooted", serialNumber).Err()
	}
	log.Debugf("attached device %q is rooted", serialNumber)
	return nil
}
