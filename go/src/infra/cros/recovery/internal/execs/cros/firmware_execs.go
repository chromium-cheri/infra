// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
)

// isFirmwareInGoodState confirms that a host's firmware is in a good state.
//
// For DUTs that run firmware tests, it's possible that the firmware on the DUT can get corrupted.
// This verify action checks whether it appears that firmware should be re-flashed using servo.
func isFirmwareInGoodState(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	// Read the AP firmware and dump the sections that we're interested in.
	cmd := `mkdir /tmp/verify_firmware;` +
		`cd /tmp/verify_firmware; ` +
		`for section in VBLOCK_A VBLOCK_B FW_MAIN_A FW_MAIN_B; ` +
		`do flashrom -p host -r -i $section:$section; ` +
		`done`
	r := args.Access.Run(ctx, args.ResourceName, cmd)
	if r.ExitCode != 0 {
		args.Access.Run(ctx, args.ResourceName, `rm -rf /tmp/verify_firmware`)
		return errors.Reason("is firmware in good state: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	cmd = `vbutil_firmware --verify /tmp/verify_firmware/VBLOCK_%s` +
		` --signpubkey /usr/share/vboot/devkeys/root_key.vbpubk` +
		` --fv /tmp/verify_firmware/FW_MAIN_%s`
	for _, val := range []string{"A", "B"} {
		r = args.Access.Run(ctx, args.ResourceName, fmt.Sprintf(cmd, val, val))
		if r.ExitCode != 0 {
			args.Access.Run(ctx, args.ResourceName, `rm -rf /tmp/verify_firmware`)
			return errors.Reason("is firmware in good state: firmware %s is in a bad state", val).Err()
		}
	}
	return nil
}

// isOnRWFirmwareStableVersionExec confirms that the DUT is currently running the stable version based on its specification.
func isOnRWFirmwareStableVersionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	stableVersion := args.DUT.StableVersion.CrosFirmwareVersion
	r := args.Access.Run(ctx, args.ResourceName, `crossystem fwid`)
	if r.ExitCode != 0 {
		return errors.Reason("on rw firmware stable version: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	currentVersion := strings.TrimSpace(r.Stdout)
	if currentVersion == "" {
		return errors.Reason("on rw firmware stable version: cannot determine current dut firmware version").Err()
	}
	if currentVersion != stableVersion {
		return errors.Reason("on rw firmware stable version: current running firmware is not stable version firmware: expected %s, found %s", stableVersion, currentVersion).Err()
	}
	return nil
}

// isRWFirmwareStableVersionAvailableExec confirms the stable firmware is up to date with the available firmware.
func isRWFirmwareStableVersionAvailableExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	modelFirmware, err := readFirmwareManifest(ctx, args)
	if err != nil {
		return errors.Annotate(err, "rw firmware stable version available").Err()
	}
	availableVersion, err := modelFirmware.getAvailableFirmware()
	if err != nil {
		return errors.Annotate(err, "rw firmware stable version available").Err()
	}
	stableVersion := args.DUT.StableVersion.CrosFirmwareVersion
	if availableVersion != stableVersion {
		return errors.Reason("stable version fw is not available in installed os").Err()
	}
	return nil
}

func init() {
	execs.Register("cros_is_firmware_in_good_state", isFirmwareInGoodState)
	execs.Register("cros_is_on_rw_firmware_stable_verion", isOnRWFirmwareStableVersionExec)
	execs.Register("cros_is_rw_firmware_stable_version_available", isRWFirmwareStableVersionAvailableExec)
}
