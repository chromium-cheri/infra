// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/retry"
	"infra/cros/recovery/tlw"
)

const (
	// Time to wait a rebooting ChromeOS, in seconds.
	normalBootingTime = 150
	// Default reboot command for ChromeOS devices.
	// Each command set sleep 1 second to wait for reaction of the command from left part.
	rebootCommand = "(echo begin 1; sync; echo end 1 \"$?\")& sleep 1;" +
		"(echo begin 2; reboot; echo end 2 \"$?\")& sleep 1;" +
		// Force reboot is not calling shutdown.
		"(echo begin 3; reboot -f; echo end 3 \"$?\")& sleep 1;" +
		// Force reboot without sync.
		"(echo begin 4; reboot -nf; echo end 4 \"$?\")& sleep 1;" +
		// telinit 6 sets run level for process initialized, which is equivalent to reboot.
		"(echo begin 5; telinit 6; echo end 5 \"$?\")"
	// The percentage of the battery that is considered to be not enough.
	minimumBatteryLevel = 80
)

// pingExec verifies the DUT is pingable.
func pingExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		return args.Access.Ping(ctx, args.ResourceName, 2)
	}, "cros dut ping")
}

// sshExec verifies ssh access to the DUT.
func sshExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		if r := args.Access.Run(ctx, args.ResourceName, "true"); r.ExitCode != 0 {
			return errors.Reason("cros dut ssh access, code: %d, %s", r.ExitCode, r.Stderr).Err()
		}
		return nil
	}, "cros dut ssh access")
}

// rebootExec reboots the cros DUT.
func rebootExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	log.Debug(ctx, "Run: %s", rebootCommand)
	r := args.Access.Run(ctx, args.ResourceName, rebootCommand)
	if r.ExitCode == -2 {
		// Client closed connected as rebooting.
		log.Debug(ctx, "Client exit as device rebooted: %s", r.Stderr)
	} else if r.ExitCode != 0 {
		return errors.Reason("cros reboot: failed, code: %d, %s", r.ExitCode, r.Stderr).Err()
	}
	log.Debug(ctx, "Stdout: %s", r.Stdout)
	return nil
}

// matchStableOSVersionToDeviceExec matches stable CrOS version to the device OS.
func matchStableOSVersionToDeviceExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	expected := args.DUT.StableVersion.CrosImage
	log.Debug(ctx, "Expected version: %s", expected)
	fromDevice, err := releaseBuildPath(ctx, args.ResourceName, args)
	if err != nil {
		return errors.Annotate(err, "match os version").Err()
	}
	fromDevice = strings.TrimSuffix(fromDevice, "\n")
	log.Debug(ctx, "Version on device: %s", fromDevice)
	if fromDevice != expected {
		return errors.Reason("match os version: mismatch, expected %q, found %q", expected, fromDevice).Err()
	}
	return nil
}

// isDefaultBootFromDiskExec confirms the resource is set to boot from disk by default.
func isDefaultBootFromDiskExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, "crossystem dev_default_boot")
	if r.ExitCode != 0 {
		return errors.Reason("default boot from disk: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	defaultBoot := strings.TrimSpace(r.Stdout)
	if defaultBoot != "disk" {
		return errors.Reason("default boot from disk: failed, expected: disk, but got: %q", defaultBoot).Err()
	}
	return nil
}

// isNotInDevModeExec confirms that the host is not in dev mode.
func isNotInDevModeExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, "crossystem devsw_boot")
	if r.ExitCode != 0 {
		return errors.Reason("not in dev mode: failed with code: %d, %q", r.ExitCode, r.Stderr).Err()
	}
	devModeResult := strings.TrimSpace(r.Stdout)
	if devModeResult != "0" {
		return errors.Reason("not in dev mode: failed").Err()
	}
	return nil
}

// matchHWIDToInvExec matches HWID from the resource to value in the Inventory.
func matchHWIDToInvExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, "crossystem hwid")
	if r.ExitCode != 0 {
		return errors.Reason("match HWID to inventory: failed with code: %d, %q", r.ExitCode, r.Stderr).Err()
	}
	expectedHWID := args.DUT.Hwid
	actualHWID := strings.TrimSpace(r.Stdout)
	if actualHWID != expectedHWID {
		return errors.Reason("match HWID to inventory: failed, expected: %q, but got %q", expectedHWID, actualHWID).Err()
	}
	return nil
}

// matchSerialNumberToInvExec matches serial number from the resource to value in the Inventory.
func matchSerialNumberToInvExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, "vpd -g serial_number")
	if r.ExitCode != 0 {
		return errors.Reason("match serial number to inventory: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
	}
	expectedSerialNumber := args.DUT.SerialNumber
	actualSerialNumber := strings.TrimSpace(r.Stdout)
	if actualSerialNumber != expectedSerialNumber {
		return errors.Reason("match serial number to inventory: failed, expected: %q, but got %q", expectedSerialNumber, expectedSerialNumber).Err()
	}
	return nil
}

// hasKernelBootPriorityChangeExec checks if kernel priority changed and waiting for reboot.
func hasKernelBootPriorityChangeExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	yes, err := IsKernelPriorityChanged(ctx, args.DUT.Name, args.Access)
	if err != nil {
		return errors.Annotate(err, "has kernel boot priority changed").Err()
	}
	if !yes {
		return errors.Reason("has kernel boot priority changed: priority not changed").Err()
	}
	return nil
}

// runShellCommandExec runs a given action exec arguments in shell.
func runShellCommandExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if len(actionArgs) != 0 {
		log.Debug(ctx, "Run shell command: arguments %s.", actionArgs)
		cmd := strings.Join(actionArgs, " ")
		r := args.Access.Run(ctx, args.ResourceName, cmd)
		if r.ExitCode != 0 {
			return errors.Reason("run shell command: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
		}
	} else {
		log.Debug(ctx, "Run shell command: no arguments passed.")
	}
	return nil
}

// isACPowerConnectedExec confirms whether the DUT is connected through AC power.
func isACPowerConnectedExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if p, err := ReadPowerInfo(ctx, args); err != nil {
		if powerByAC, err := p.PowerByAC(); err != nil {
			if !powerByAC {
				return errors.Reason("ac power connected: is not plugged in").Err()
			} else {
				return nil
			}
		} else {
			return errors.Annotate(err, "error loading AC power information").Err()
		}
	} else {
		return errors.Annotate(err, "error loading the battery information").Err()
	}
}

// matchBatteryPresentToInvExec confirms whether the DUT is powered by Battery.
func matchBatteryPresentToInvExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT.PowerSupplyType == tlw.PowerSupplyTypeBattery {
		if p, err := ReadPowerInfo(ctx, args); err != nil {
			if hasBattery, err := p.HasBattery(); err != nil {
				if !hasBattery {
					return errors.Reason("battery power connected: failed, Battery is not presented but expected! Probably hardware issue.").Err()
				} else {
					return nil
				}
			} else {
				return errors.Annotate(err, "error checking whether it has battery").Err()
			}
		} else {
			return errors.Annotate(err, "error loading the battery information").Err()
		}
	} else {
		return errors.Reason("battery power connected: failed, Primary power source of the devices is not battery.").Err()
	}
}

// batteryHasEnoughChargeExec confirms the battery has enough charge.
func batteryHasEnoughChargeExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if p, err := ReadPowerInfo(ctx, args); err != nil {
		if currentLevel, err := p.BatteryLevel(); err == nil {
			if currentLevel < minimumBatteryLevel {
				return errors.Reason("battery has enough charge: failed, battery's current level is less than %d", minimumBatteryLevel).Err()
			} else {
				return nil
			}
		} else {
			return errors.Annotate(err, "error reading battery level").Err()
		}
	} else {
		return errors.Annotate(err, "error loading the battery information").Err()
	}
}

// isBatteryNotDischargingExec confirms the battery is not discharging.
func isBatteryNotDischargingExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if p, err := ReadPowerInfo(ctx, args); err != nil {
		if isDischarging, err := p.IsBatteryDischarging(); err == nil {
			if isDischarging {
				return errors.Reason("battery not discharging: failed, battery is in discharging state").Err()
			} else {
				return nil
			}
		} else {
			return errors.Annotate(err, "Error reading charging state information").Err()
		}
	} else {
		return errors.Annotate(err, "error loading the battery information").Err()
	}
}

func init() {
	execs.Register("cros_ping", pingExec)
	execs.Register("cros_ssh", sshExec)
	execs.Register("cros_reboot", rebootExec)
	execs.Register("cros_match_stable_os_version_to_device", matchStableOSVersionToDeviceExec)
	execs.Register("cros_is_default_boot_from_disk", isDefaultBootFromDiskExec)
	execs.Register("cros_is_not_in_dev_mode", isNotInDevModeExec)
	execs.Register("cros_match_hwid_to_inventory", matchHWIDToInvExec)
	execs.Register("cros_match_serial_number_inventory", matchSerialNumberToInvExec)
	execs.Register("cros_has_kernel_priority_change", hasKernelBootPriorityChangeExec)
	execs.Register("cros_run_shell_command", runShellCommandExec)
	execs.Register("cros_is_ac_power_connected", isACPowerConnectedExec)
	execs.Register("cros_match_battery_present_to_inventory", matchBatteryPresentToInvExec)
	execs.Register("cros_battery_has_enough_charge", batteryHasEnoughChargeExec)
	execs.Register("cros_is_battery_not_charging", isBatteryNotDischargingExec)
}
