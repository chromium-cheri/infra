// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	// Time between an usb disk plugged-in and detected in the system.
	usbDetectionDelay = 5

	// The maximum duration for badblocks command
	badBlocksTimeout = 7200

	// The maximum duration for fdisk command
	fdiskTimeout = 30
)

// NOTE: That is just fake execs for local testing during developing.
// TODO(otabek@): Replace with real execs.

func servodInitActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	req := &tlw.InitServodRequest{
		Resource: args.DUT.Name,
		Options:  defaultServodOptions,
	}
	if err := args.Access.InitServod(ctx, req); err != nil {
		return errors.Annotate(err, "init servod").Err()
	}
	return nil
}

func servodStopActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if err := args.Access.StopServod(ctx, args.DUT.Name); err != nil {
		return errors.Annotate(err, "stop servod").Err()
	}
	return nil
}

func servodRestartActionExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if err := servodStopActionExec(ctx, args, actionArgs); err != nil {
		log.Debug(ctx, "Servod restart: fail stop servod. Error: %s", err)
	}
	if err := servodInitActionExec(ctx, args, actionArgs); err != nil {
		return errors.Annotate(err, "restart servod").Err()
	}
	return nil
}

func getUSBPathOnDut(ctx context.Context, args *execs.RunArgs) (string, error) {
	// switch USB on servo multiplexer to the DUT-side
	_, err := ServodCallSet(ctx, args, "image_usbkey_direction", "dut_sees_usbkey")
	if err != nil {
		return "", errors.Annotate(err, "get usb path on dut: could not switch USB to DUT").Err()
	}
	// A detection delay is required when attaching this USB drive to DUT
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
			newCtx, cancel := context.WithTimeout(ctx, fdiskTimeout)
			defer cancel()
			fdiskResult := args.Access.Run(newCtx, args.DUT.Name, fmt.Sprintf("fdisk -l %s", p))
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
	newCtx, cancel := context.WithTimeout(ctx, badBlocksTimeout)
	defer cancel()
	r := args.Access.Run(newCtx, host, command)
	if r.ExitCode != 0 {
		return "", errors.Reason("run check on host: could not successfully complete check").Err()
	}
	if len(strings.TrimSpace(r.Stdout)) > 0 {
		return tlw.HardwareStateNeedReplacement, nil
	}
	return tlw.HardwareStateNormal, nil
}

func auditUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	dutUsb, _ := getUSBPathOnDut(ctx, args)
	if dutUsb != "" {
		state, err := runCheckOnHost(ctx, args, args.DUT.Name, dutUsb)
		if err != nil {
			return errors.Reason("audit usb key: could not check DUT usb path %q", dutUsb).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	} else {
		result, err := ServodCallGet(ctx, args, "image_usbkey_dev")
		if err != nil {
			// A dependency has already checked that the Servo USB is
			// available. But here we again check that no errors
			// occurred while determining USB path, in case something
			// changed between execution of dependency, and this
			// operation.
			return errors.Annotate(err, "audit usb key: could not obtain usb path on servo: %q", err).Err()
		}
		servoUsbPath := result.Value.GetString_()
		if servoUsbPath == "" {
			return errors.Reason("audit usb key: the path to usb drive is empty").Err()
		}
		state, err := runCheckOnHost(ctx, args, args.DUT.ServoHost.Name, servoUsbPath)
		if err != nil {
			return errors.Annotate(err, "audit usb key: could not check DUT usb path %q on servo", servoUsbPath).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	}
	return nil
}

func detectServoUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	// We empty-out any initial state of the UsbkeyState since we are
	// beginning a new verification process and will determine the
	// state afresh here.
	args.DUT.ServoHost.UsbkeyState = ""
	res, err := ServodCallGet(ctx, args, "image_usbkey_dev")
	if err != nil {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Annotate(err, "detect servo usb key: could not obtain usb path on servo: %q", err).Err()
	} else if res.Value.GetString_() == "" {
		return errors.Reason("detect servo usb key: the path to usb drive is empty").Err()
	}
	servoUsbPath := res.Value.GetString_()
	log.Debug(ctx, "Detect Servo USB Key: USB-key path: %s.", servoUsbPath)
	r := args.Access.Run(ctx, args.DUT.ServoHost.Name, fmt.Sprintf("fdisk -l %s", servoUsbPath))
	if r.ExitCode != 0 {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Reason("detect servo usb key: could not determine whether %q is a valid usb path", servoUsbPath).Err()
	}
	// We were able to detect the path of the USB drive. However, we
	// don't yet know whether this drive is in working condition or
	// not. A subsequent action will determine this. So at this time,
	// we continue with the empty value of the UsbkeyState, because
	// the appropriate state is yet to be determined.
	return nil
}

func init() {
	execs.Register("servo_host_servod_init", servodInitActionExec)
	execs.Register("servo_host_servod_stop", servodStopActionExec)
	execs.Register("servo_host_servod_restart", servodRestartActionExec)
	execs.Register("servo_detect_usbkey", detectServoUSBKey)
	execs.Register("servo_audit_usbkey", auditUSBKey)
}
