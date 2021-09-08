// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/internal/retry"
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

// isFileSystemWritable confirms each of the file system is writable.
func isFileSystemWritableExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	testDirs := []string{"/mnt/stateful_partition", "/var/tmp"}
	for _, testDir := range testDirs {
		filename := filepath.Join(testDir, "writable_my_test_file")
		// TODO: read the value of path from actionArgs
		command := fmt.Sprintf("touch %s && rm %s", filename, filename)
		r := args.Access.Run(ctx, args.ResourceName, command)
		if r.ExitCode != 0 {
			log.Debug(ctx, "Cannot create a file in %s! \n Probably the FS is read-only", testDir)
			return errors.Reason("file system writtable: failed with code: %d and %q", r.ExitCode, r.Stderr).Err()
		}
	}
	return nil
}

// isPythonWorking confirm the presence of a working Python interpreter.
func isPythonWorkingExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, `python -c "import json"`)
	if r.ExitCode != 0 {
		if r.ExitCode == 127 {
			rNew := args.Access.Run(ctx, args.ResourceName, "which python")
			if rNew.ExitCode != 0 && rNew.Stdout == "" {
				return errors.Reason("python working: failed, Python is missing; may be caused by powerwash").Err()
			}
		}
		return errors.Reason("python working: failed, The python interpreter is broken").Err()
	}
	return nil
}

// hasEXT4fsErrorNotOccurred confirms we have not seen critical file system kernel errors
func hasEXT4fsErrorNotOccurredExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	// grep for stateful FS errors of the type "EXT4-fs error (device sda1):"
	command := `dmesg | grep -E "EXT4-fs error \(device $(cut -d ' ' -f 5,9 /proc/$$/mountinfo | grep -e '^/mnt/stateful_partition ' | cut -d ' ' -f 2 | cut -d '/' -f 3)\):"`
	r := args.Access.Run(ctx, args.ResourceName, command)
	if strings.TrimSpace(r.Stdout) != "" {
		sample := strings.Split(r.Stdout, `\n`)[0]
		log.Error(ctx, sample)
		return errors.Reason("ext4fs error not occurred: failed, Saw file system error: %s", sample).Err()
	}
	// Check for other critical FS errors.
	command = `dmesg | grep "This should not happen!!  Data will be lost"`
	r = args.Access.Run(ctx, args.ResourceName, command)
	if strings.TrimSpace(r.Stdout) != "" {
		return errors.Reason("ext4fs error not occurred: failed, Saw file system error: Data will be lost").Err()
	} else {
		log.Debug(ctx, "Could not determine stateful mount.")
	}
	return nil
}

// isEnrollmentInCleanState confirms that the device's enrollment state is clean
/*
	Verify that the device's enrollment state is clean.

    There are two "flags" that generate 3 possible enrollment states here.
    Flag 1 - The presence of install attributes file in
             /home/.shadow/install_attributes.pb

    Flag 2 - The value of "check_enrollment" from VPD. Can be obtained by
             reading the cache file in
             /mnt/stateful_partition/unencrypted/cache/vpd/full-v2.txt

    The states:
    State 1 - Device is enrolled, means flag 1 is true and in
              flag 2 check_enrollment=1
    State 2 - Device is consumer owned, means flag 1 is true and in
              flag 2 check_enrollment=0
    State 3 - Device is enrolled and has been powerwashed, means flag 1 is
              false. If the value in flag 2 is check_enrollment=1 then the
              device will perform forced re-enrollment check and depending
              on the response from the server might force the device to enroll
              again. If the value is check_enrollment=0, then device can be
              used like a new device.

    We consider state 1, and first scenario(check_enrollment=1) of state 3
    as unacceptable state here as they may interfere with normal tests.
*/
func isEnrollmentInCleanStateExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	log.Debug(ctx, "checking enrollment state from VPD cache...")
	VPD_CACHE := `/mnt/stateful_partition/unencrypted/cache/vpd/full-v2.txt`
	command := fmt.Sprintf(`grep "check_enrollment" %s`, VPD_CACHE)
	r := args.Access.Run(ctx, args.ResourceName, command)
	if r.ExitCode == 0 {
		result := strings.TrimSpace(r.Stdout)
		log.Debug(ctx, "Enrollment state in VPD cache: %s", result)
		if result != `"check_enrollment"="0"` {
			return errors.Reason("enrollment in clean state: failed, The device is enrolled, it may interfere with some tests").Err()
		}
		return nil
	}
	log.Error(ctx, "Unexpected error occured during verify enrollment state in VPD cache, skipping verify process.")
	return nil
}

// isLastProvisionSuccessfulExec confirms that the DUT successfully finished its last provision job.
func isLastProvisionSuccessfulExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.Access.Run(ctx, args.ResourceName, "test -f /var/tmp/provision_failed")
	if r.ExitCode == 0 {
		return errors.Reason("last provision successful: failed, last provision on this DUT failed").Err()
	}
	return nil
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
	execs.Register("cros_is_file_system_writable", isFileSystemWritableExec)
	execs.Register("cros_is_python_working", isPythonWorkingExec)
	execs.Register("cros_has_ext4fs_not_occurred", hasEXT4fsErrorNotOccurredExec)
	execs.Register("is_enrollment_in_clean_state", isEnrollmentInCleanStateExec)
	execs.Register("is_last_provision_successful", isLastProvisionSuccessfulExec)
}
