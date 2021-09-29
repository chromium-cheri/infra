// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// isFirmwareInGoodState confirms that a host's firmware is in a good state.
//
// For DUTs that run firmware tests, it's possible that the firmware on the DUT can get corrupted.
// This verify action checks whether it appears that firmware should be re-flashed using servo.
func isFirmwareInGoodState(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	// Read the AP firmware and dump the sections that we're interested in.
	cmd :=
		`mkdir /tmp/verify_firmware;` +
			`cd /tmp/verify_firmware; ` +
			`for section in VBLOCK_A VBLOCK_B FW_MAIN_A FW_MAIN_B; ` +
			`do flashrom -p host -r -i $section:$section; ` +
			`done`
	r := args.Access.Run(ctx, args.ResourceName, cmd)
	if r.ExitCode != 0 {
		args.Access.Run(ctx, args.ResourceName, `rm -rf /tmp/verify_firmware`)
		return errors.Reason("is firmware in good state: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	cmd =
		`vbutil_firmware --verify /tmp/verify_firmware/VBLOCK_%s` +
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

// hasAssignedStableFirmwareVersionExec confirms that a DUT has assigned stable firmware version.
func hasAssignedStableFirmwareVersionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	stableVersion := args.DUT.StableVersion
	if stableVersion == nil {
		return errors.Reason("has assigned stable firmware version: no stable version info found in dut").Err()
	}
	if stableVersion.CrosFirmwareVersion == "" {
		return errors.Reason("has assigned stable firmware version: no cros firmware version info found in stable version info of the du").Err()
	}
	return nil
}

// isCurrentRunningFirmwareStableVersionExec confirms that the DUT is currently running the stable version based on its specification.
func isCurrentRunningFirmwareStableVersionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	stableVersion := args.DUT.StableVersion.CrosFirmwareVersion
	r := args.Access.Run(ctx, args.ResourceName, `crossystem fwid`)
	if r.ExitCode != 0 {
		return errors.Reason("current running firmware stable version: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	currentVersion := strings.TrimSpace(r.Stdout)
	if currentVersion == "" {
		return errors.Reason("current running firmware stable version: cannot determine current dut firmware version").Err()
	}
	if currentVersion != stableVersion {
		return errors.Reason("current running firmware stable version: current running firmware is not stable version firmware: expected %s, found %s", stableVersion, currentVersion).Err()
	}
	return nil
}

// isStableFirmwareInOSExec confirms the stable firmware is up to date with the avaiable firmware.
func isStableFirmwareInOSExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, `chromeos-firmwareupdate --manifest`)
	if r.ExitCode != 0 {
		return errors.Reason("stable firmware up to date; failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	firmwareUpdateResultMap := make(map[string]ModelFirmware)
	if err := json.Unmarshal([]byte(r.Stdout), &firmwareUpdateResultMap); err != nil {
		return errors.Annotate(err, "stable firmware up to date: cannot convert command line output to map type").Err()
	}
	modelFirmware, ok := firmwareUpdateResultMap[args.DUT.Model]
	if !ok {
		return errors.Reason("stable firmware up to date: no %s info found in the firmware update output", args.DUT.Model).Err()
	}
	availableVersion, err := modelFirmware.getAvailableFirmware()
	if err != nil {
		return errors.Annotate(err, "stable firmware up to date: cannot get available firmware info for %s", args.DUT.Model).Err()
	}
	availableVersion = strings.TrimSpace(availableVersion)
	if availableVersion == "" {
		log.Error(ctx, "stable firmware up to date: supplied firmware version in os cannot be determined")
		return nil
	}
	stableVersion := args.DUT.StableVersion.CrosFirmwareVersion
	if availableVersion != stableVersion {
		currentVersion := strings.TrimSpace(args.Access.Run(ctx, args.ResourceName, `crossystem fwid`).Stdout)
		return errors.Reason("dut firmware requires update from %s to %s", currentVersion, stableVersion).Err()
	}
	return nil
}

func init() {
	execs.Register("cros_is_firmware_in_good_state", isFirmwareInGoodState)
	execs.Register("cros_has_assigned_stable_firmware_version", hasAssignedStableFirmwareVersionExec)
	execs.Register("cros_is_current_running_firmware_stable_verion", isCurrentRunningFirmwareStableVersionExec)
	execs.Register("cros_is_stable_firmware_in_os", isStableFirmwareInOSExec)
}
