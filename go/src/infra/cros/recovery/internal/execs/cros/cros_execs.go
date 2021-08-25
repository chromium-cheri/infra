// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/servo"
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
	// time delay between plugging-in a USB drive plugged-in and detected in the system
	usbDetectionDelay = 5
)

// pingExec verifies the DUT is pingable.
func pingExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		return args.Access.Ping(ctx, args.DUT.Name, 2)
	}, "cros dut ping")
}

// sshExec verifies ssh access to the DUT.
func sshExec(ctx context.Context, args *execs.RunArgs) error {
	return retry.WithTimeout(ctx, 20*time.Second, normalBootingTime, func() error {
		if r := args.Access.Run(ctx, args.DUT.Name, "true"); r.ExitCode != 0 {
			return errors.Reason("cros dut ssh access, code: %d, %s", r.ExitCode, r.Stderr).Err()
		}
		return nil
	}, "cros dut ssh access")
}

// rebootExec reboots the cros DUT.
func rebootExec(ctx context.Context, args *execs.RunArgs) error {
	log.Debug(ctx, "Run: %s", rebootCommand)
	r := args.Access.Run(ctx, args.DUT.Name, rebootCommand)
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
func matchStableOSVersionToDeviceExec(ctx context.Context, args *execs.RunArgs) error {
	expected := args.DUT.StableVersion.CrosImage
	log.Debug(ctx, "Expected version: %s", expected)
	fromDevice, err := releaseBuildPath(ctx, args.DUT.Name, args)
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

func getUSBPathOnDut(ctx context.Context, args *execs.RunArgs) (string, error) {
	// switch USB on servo multiplexer to the DUT-side
	_, err := servo.ServodCallSet(ctx, args, "image_usbkey_direction", "dut_sees_usbkey")
	if err != nil {
		return "", errors.Annotate(err, "get usb path on dut: could not switch USB to DUT").Err()
	}
	// add a detection delay when attaching this USB drive to DUT
	time.Sleep(usbDetectionDelay * time.Second)
	cmd := fmt.Sprintf("ls /dev/sd[a-z]")
	r := args.Access.Run(ctx, args.DUT.Name, cmd)
	if r.ExitCode != 0 {
		return "", errors.Reason("get usb path on dut: could not determine the path").Err()
	}
	for _, p := range strings.Split(r.Stdout, "\n") {
		cmd := fmt.Sprintf(". /usr/share/misc/chromeos-common.sh; get_device_type %s", p)
		newResult := args.Access.Run(ctx, args.DUT.Name, cmd)
		if newResult.ExitCode != 0 {
			return "", errors.Reason("get usb path on dut: could not check %q", p).Err()
		}
		if strings.TrimSpace(newResult.Stdout) == "USB" {
			// todo: introduce ignore status and timeout
			fdiskResult := args.Access.Run(ctx, args.DUT.Name, fmt.Sprintf("fdisk -l %s", p))
			if fdiskResult.ExitCode == 0 {
				return p, nil
			}
		}
	}
	// no USB path was found on this DUT
	return "", nil
}

func runCheckOnHost(ctx context.Context, args *execs.RunArgs, host string, usbPath string) (tlw.HardwareState, error) {
	command := fmt.Sprintf("badblocks -w -e 100 -b 4096 -t random %s", usbPath)
	log.Debug(ctx, "Executing %q", command)
	r := args.Access.Run(ctx, host, command)
	if r.ExitCode != 0 {
		return "", errors.Reason("run check on host: could not successfully complete check").Err()
	}
	if len(strings.TrimSpace(r.Stdout)) > 0 {
		return tlw.HardwareStateNeedReplacement, nil
	}
	return tlw.HardwareStateNormal, nil
}

func auditUSBKey(ctx context.Context, args *execs.RunArgs) error {
	if err := servo.SSHServoHostActionExec(ctx, args); err != nil {
		log.Debug(ctx, "audit usb key: servo is not initialized, skipping validation")
		return nil
	}
	args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected

	// this obtains the path of usb drive on servo from host side.
	res, err := servo.ServodCallGet(ctx, args, "image_usbkey_dev")
	if err != nil {
		return errors.Annotate(err, "audit usb key: could not obtain usb path on servo: %q", err).Err()
	} else if res.Value.GetString_() == "" {
		return errors.Reason("audit usb key: the path to usb drive is empty: %q", err).Err()
	}
	servoUsbPath := res.Value.GetString_()
	log.Debug(ctx, "AuditUSBKey: USB-key path: %s.", servoUsbPath)
	r := args.Access.Run(ctx, args.DUT.ServoHost.Name, fmt.Sprintf("fdisk -l %s", servoUsbPath))
	if r.ExitCode != 0 {
		return errors.Reason("audit usb key: could not determine whether %q is a valid usb path", servoUsbPath).Err()
	}

	err = sshExec(ctx, args)
	if err == nil {
		// run on dut
		dutUsb, err := getUSBPathOnDut(ctx, args)
		if err != nil {
			return errors.Reason("audit usb key: could not determine USB path on DUT").Err()
		}
		state, err := runCheckOnHost(ctx, args, args.DUT.Name, dutUsb)
		if err != nil {
			return errors.Reason("audit usb key: could not check DUT usb path %q", dutUsb).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	} else {
		state, err := runCheckOnHost(ctx, args, args.DUT.Name, servoUsbPath)
		if err != nil {
			return errors.Reason("audit usb key: could not check servo USB path %q", servoUsbPath).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	}
	return nil
}

func init() {
	execs.Register("cros_ping", pingExec)
	execs.Register("cros_ssh", sshExec)
	execs.Register("cros_reboot", rebootExec)
	execs.Register("cros_match_stable_os_version_to_device", matchStableOSVersionToDeviceExec)
	execs.Register("cros_audit_usbkey", auditUSBKey)
}
