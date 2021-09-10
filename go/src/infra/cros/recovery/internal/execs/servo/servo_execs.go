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
	"infra/cros/recovery/internal/execs/cros"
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

	// The prefix of the badblocks command for verifying USB
	// drives. The USB-drive path will be attached to it when
	// badblocks needs to be executed on a drive.
	badBlocksCommandPrefix = "badblocks -w -e 100 -b 4096 -t random"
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

func servoDetectUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	res, err := ServodCallGet(ctx, args, "image_usbkey_dev")
	if err != nil {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Annotate(err, "servo detect usb key: could not obtain usb path on servo: %q", err).Err()
	} else if res.Value.GetString_() == "" {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		return errors.Reason("servo detect usb key: the path to usb drive is empty").Err()
	}
	servoUsbPath := res.Value.GetString_()
	log.Debug(ctx, "Servo Detect USB-Key: USB-key path: %s.", servoUsbPath)
	r := args.Access.Run(ctx, args.DUT.ServoHost.Name, fmt.Sprintf("fdisk -l %s", servoUsbPath))
	if r.ExitCode != 0 {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNotDetected
		log.Debug(ctx, "Servo Detect USB-Key: fdisk command did not succeed, exit code %q.", r.ExitCode)
		return errors.Reason("servo detect usb key: could not determine whether %q is a valid usb path", servoUsbPath).Err()
	}
	if args.DUT.ServoHost.UsbkeyState == tlw.HardwareStateNeedReplacement {
		// This device has been marked for replacement. A further
		// audit action is required to correct this.
		log.Debug(ctx, "Servo Detect USB-Key: device marked for replacement.")
	} else {
		args.DUT.ServoHost.UsbkeyState = tlw.HardwareStateNormal
	}
	return nil
}

func getUSBDrivePathOnDut(ctx context.Context, args *execs.RunArgs) (string, error) {
	// switch USB on servo multiplexer to the DUT-side
	if _, err := ServodCallSet(ctx, args, "image_usbkey_direction", "dut_sees_usbkey"); err != nil {
		return "", errors.Annotate(err, "get usb drive path on dut: could not switch USB to DUT").Err()
	}
	// A detection delay is required when attaching this USB drive to DUT
	time.Sleep(usbDetectionDelay * time.Second)
	r := args.Access.Run(ctx, args.DUT.Name, "ls /dev/sd[a-z]")
	if r.ExitCode != 0 {
		return "", errors.Reason("get usb drive path on dut: did not find any USB Drive connected to the DUT as we checked that DUT is up").Err()
	}
	for _, p := range strings.Split(strings.TrimSpace(r.Stdout), "\n") {
		cmd := fmt.Sprintf(". /usr/share/misc/chromeos-common.sh; get_device_type %s", p)
		newResult := args.Access.Run(ctx, args.DUT.Name, cmd)
		if newResult.ExitCode != 0 {
			return "", errors.Reason("get usb drive path on dut: could not check %q", p).Err()
		}
		if strings.TrimSpace(newResult.Stdout) == "USB" {
			newCtx, cancel := context.WithTimeout(ctx, fdiskTimeout)
			defer cancel()
			fdiskResult := args.Access.Run(newCtx, args.DUT.Name, fmt.Sprintf("fdisk -l %s", p))
			if fdiskResult.ExitCode == 0 {
				return p, nil
			} else {
				log.Debug(ctx, "get USB Drive Path On Dut: checked candidate usb drive path %q and found it incorrect.", p)
			}
		}
	}
	log.Debug(ctx, "get USB Drive Path On Dut: did not find any valid USB drive path on the DUT.")
	return "", nil
}

func runCheckOnHost(ctx context.Context, args *execs.RunArgs, resourceName string, usbPath string) (tlw.HardwareState, error) {
	command := fmt.Sprintf("%s %s", badBlocksCommandPrefix, usbPath)
	log.Debug(ctx, "Run Check On Host: Executing %q", command)
	newCtx, cancel := context.WithTimeout(ctx, badBlocksTimeout)
	defer cancel()
	r := args.Access.Run(newCtx, resourceName, command)
	if r.ExitCode != 0 {
		return "", errors.Reason("run check on host: could not successfully complete check").Err()
	}
	if len(strings.TrimSpace(r.Stdout)) > 0 {
		return tlw.HardwareStateNeedReplacement, nil
	}
	return tlw.HardwareStateNormal, nil
}

func servoAuditUSBKey(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT.ServoHost.UsbkeyState == tlw.HardwareStateNotDetected {
		// Ideally, this situation should never arise. There is an
		// upstream dependency check on USB path which returns an
		// error if USB is not detected. However, to ensure
		// robustness, we also check here that if USB is not detected,
		// we do not attempt to audit it now.
		log.Debug(ctx, "Servo Audit USB-Key: cannot audit because servo host usb state is %q.", args.DUT.ServoHost.UsbkeyState)
		return errors.Reason("servo audit usb key: cannot audit USB drive because it is %q", args.DUT.ServoHost.UsbkeyState).Err()
	}
	dutUsb := ""
	if cros.IsSSHable(ctx, args, args.DUT.Name) == nil {
		log.Debug(ctx, "Servo Audit USB Key: %q is reachable through SSH", args.DUT.Name)
		dutUsb, _ = getUSBDrivePathOnDut(ctx, args)
	} else {
		log.Debug(ctx, "Servo Audit USB Key: cannot continue audit because %q is not reachable through SSH", args.DUT.Name)
	}
	if dutUsb != "" {
		// DUT is reachable, and we found a USB drive on it.
		state, err := runCheckOnHost(ctx, args, args.DUT.Name, dutUsb)
		if err != nil {
			return errors.Reason("servo audit usb key: could not check DUT usb path %q", dutUsb).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	} else {
		// Either the DUT is not reachable, or it does not have a USB
		// drive attached to it.

		// This statement obtains the path of usb drive on
		// servo-host. It also switches the USB drive on servo
		// multiplexer to servo-host.
		result, err := ServodCallGet(ctx, args, "image_usbkey_dev")
		if err != nil {
			// A dependency has already checked that the Servo USB is
			// available. But here we again check that no errors
			// occurred while determining USB path, in case something
			// changed between execution of dependency, and this
			// operation.
			return errors.Annotate(err, "servo audit usb key: could not obtain usb path on servo: %q", err).Err()
		}
		servoUsbPath := strings.TrimSpace(result.Value.GetString_())
		if servoUsbPath == "" {
			log.Debug(ctx, "Servo Audit USB Key: cannot continue audit because the path to USB-Drive is empty")
			return errors.Reason("servo audit usb key: the path to usb drive is empty").Err()
		}
		state, err := runCheckOnHost(ctx, args, args.DUT.ServoHost.Name, servoUsbPath)
		if err != nil {
			log.Debug(ctx, "Servo Audit USB Key: error %q during audit of USB-Drive", err)
			return errors.Annotate(err, "servo audit usb key: could not check usb path %q on servo-host %q", servoUsbPath, args.DUT.ServoHost.Name).Err()
		}
		args.DUT.ServoHost.UsbkeyState = state
	}
	return nil
}

func init() {
	execs.Register("servo_host_servod_init", servodInitActionExec)
	execs.Register("servo_host_servod_stop", servodStopActionExec)
	execs.Register("servo_host_servod_restart", servodRestartActionExec)
	execs.Register("servo_detect_usbkey", servoDetectUSBKey)
	execs.Register("servo_audit_usbkey", servoAuditUSBKey)
}
