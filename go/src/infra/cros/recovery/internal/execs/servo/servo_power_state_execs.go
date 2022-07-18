// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/servo/topology"
	"infra/cros/recovery/internal/log"
)

// servoPowerCycleRootServoExec resets(power-cycle) the servo via smart usbhub.
func servoPowerCycleRootServoExec(ctx context.Context, info *execs.ExecInfo) error {
	if err := servoPowerStateHelper(ctx, info, "power-cycle"); err != nil {
		return errors.Annotate(err, "servo power cycle root servo exec").Err()
	}
	return nil
}

// servoRebootRootServoExec reboots the servo via smart usbhub.
func servoRebootRootServoExec(ctx context.Context, info *execs.ExecInfo) error {
	if err := servoPowerStateHelper(ctx, info, "reboot"); err != nil {
		return errors.Annotate(err, "servo reboot root servo exec").Err()
	}
	return nil
}

// servoPowerStateHelper executes the specified power-state change
// command on the servo device attached to the servo host.
func servoPowerStateHelper(ctx context.Context, info *execs.ExecInfo, cmd string) error {
	argsMap := info.GetActionArgs(ctx)
	// Timeout for changing the powerstate on servo. Default to be 30s.
	resetTimeout := argsMap.AsDuration(ctx, "reset_timeout", 30, time.Second)
	// Timeout to wait after changing the powerstate on servo. Default to be 20s.
	waitTimeout := argsMap.AsDuration(ctx, "wait_timeout", 20, time.Second)
	run := info.DefaultRunner()
	servoInfo := info.GetChromeos().GetServo()
	var smartUsbhubPresent = false
	defer func() {
		servoInfo.SmartUsbhubPresent = smartUsbhubPresent
	}()
	servoSerial := servoInfo.SerialNumber
	// Get the usb devnum before the changing the power-state.
	preResetDevnum, err := topology.GetServoUsbDevnum(ctx, run, servoSerial)
	if err != nil {
		return errors.Annotate(err, "servo power state helper: find the servo").Err()
	}
	log.Infof(ctx, "Servo usb devnum before %s: %s", cmd, preResetDevnum)
	// changing the power-state
	log.Infof(ctx, "Updating the power-state on servo through smart usbhub.")
	if _, err := run(ctx, resetTimeout, "servodtool", "device", "-s", servoSerial, cmd); err != nil {
		log.Warningf(ctx, `Failed to update power-state on servo with serial: %s. Please ignore this error if the DUT is not connected to a smart usbhub`, servoSerial)
		return errors.Annotate(err, "servo power state helper").Err()
	}
	// Since we are able to run the servodtool command it implies the
	// smartUsb is present.
	smartUsbhubPresent = true
	log.Debugf(ctx, "Wait %v for servo to come back from power-state change.", waitTimeout)
	time.Sleep(waitTimeout)
	// Reset authorized flag fror servo-hub for servo v4p1 only.
	if ResetUsbkeyAuthorized(ctx, run, servoSerial, info.GetChromeos().GetServo().ServodType) != nil {
		return errors.Annotate(err, "servo power state helper").Err()
	}
	// Get the usb devnum after changing the power-state
	postResetDevnum, err := topology.GetServoUsbDevnum(ctx, run, servoSerial)
	if err != nil {
		return errors.Annotate(err, "servo power state helper: after rest").Err()
	}
	log.Infof(ctx, "Servo usb devnum after changing the power-state: %s", postResetDevnum)
	if preResetDevnum == "" || postResetDevnum == "" {
		log.Infof(ctx, "Servo power-state change completed but unable to verify devnum change!")
	} else if preResetDevnum != postResetDevnum {
		log.Infof(ctx, "Changing power-state on servo with serial %s completed successfully!", servoSerial)
	} else {
		log.Infof(ctx, "Servo power-state change completed but devnum is still not changed!")
	}
	return nil
}

func init() {
	execs.Register("servo_power_cycle_root_servo", servoPowerCycleRootServoExec)
	execs.Register("servo_reboot_root_servo", servoRebootRootServoExec)
}
