// Copyright 2021 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// servoVerifyPortNumberExec verifies that the servo host attached to
// the DUT has a port number configured for running servod daemon on
// the servo host.
func servoVerifyPortNumberExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if args.DUT != nil && args.DUT.ServoHost != nil && args.DUT.ServoHost.ServodPort > 9000 {
		log.Debug(ctx, "Servo Verify Port Number Exec: %d", args.DUT.ServoHost.ServodPort)
		return nil
	}
	return errors.Reason("servo verify port number: port number is not available").Err()
}

// servoVerifyV4Exec verifies whether the servo attached to the servo
// host if of type V4.
func servoVerifyV4Exec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	sType, err := WrappedServoType(ctx, args)
	if err != nil {
		log.Debug(ctx, "Servo Verify V4: could not determine the servo type")
		return errors.Annotate(err, "servo verify v4").Err()
	}
	if !sType.IsV4() {
		log.Debug(ctx, "Servo Verify V4: servo type is neither V4, or V4P1.")
		return errors.Reason("servo verify v4: servo type %q is not V4.", sType).Err()
	}
	return nil
}

// servoVerifyV4TypeCExec verifies whether the type of a V4 servo is
// type-c or not.
//
// This applies only to servo V4.
func servoVerifyV4TypeCExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	dutConnectionTypeControl := "root.dut_connection_type"
	connectionType, err := servodGetString(ctx, args, dutConnectionTypeControl)
	if err != nil {
		return errors.Annotate(err, "servo verify v4 type c").Err()
	}
	if connectionType == "" {
		return errors.Reason("servo verify v4 type c: value of control %q is empty.", dutConnectionTypeControl).Err()
	}
	if connectionType != "type-c" {
		return errors.Reason("servo verify v4 type c: connection type %q does not correspond to type-c.", connectionType).Err()
	}
	return nil
}

// servoVerifyV3Exec verifies whether the servo attached to the servo
// host if of type V3.
func servoVerifyV3Exec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	sType, err := WrappedServoType(ctx, args)
	if err != nil {
		log.Debug(ctx, "Servo Verify V3: could not determine the servo type")
		return errors.Annotate(err, "servo verify v3").Err()
	}
	if sType.IsV3() {
		return nil
	}
	log.Debug(ctx, "Servo Verify V3: servo type is not V3.")
	return errors.Reason("servo verify v3: servo type %q is not V3.", sType).Err()
}

// servoVerifyServoMicroExec verifies whether the servo attached to
// the servo host if of type servo micro.
func servoVerifyServoMicroExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	sType, err := WrappedServoType(ctx, args)
	if err != nil {
		log.Debug(ctx, "Servo Verify Servo Micro: could not determine the servo type")
		return errors.Annotate(err, "servo verify servo micro").Err()
	}
	if !sType.IsMicro() {
		log.Debug(ctx, "Servo Verify servo micro: servo type is not servo micro.")
		return errors.Reason("servo verify servo micro: servo type %q is not servo micro.", sType).Err()
	}
	return nil
}

// servoIsDualSetupExec verifies whether the servo attached to the
// servo host has dual setup.
func servoIsDualSetupExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	sType, err := WrappedServoType(ctx, args)
	if err != nil {
		log.Debug(ctx, "Servo Is Dual Setup : could not determine the servo type")
		return errors.Annotate(err, "servo is dual setup").Err()
	}
	if sType.IsDualSetup() {
		return nil
	}
	log.Debug(ctx, "Servo Is Dual Setup: servo type is not dual setup.")
	return errors.Reason("servo is dual setup: servo type %q is not dual setup.", sType).Err()
}

// servoHasCCDCr50Exec verifies whether the type of a V4 servo is
// ccd_cr50.
func servoHasCCDCr50Exec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	sType, err := WrappedServoType(ctx, args)
	if err != nil {
		return errors.Annotate(err, "servo has ccd cr50").Err()
	}
	if sType.IsDualSetup() {
		log.Debug(ctx, "Servo Has Ccd Cr50: servo has dual setup, thus, it also has CCD.")
		return nil
	}
	s, err := mainServoDeviceHelper(sType.String())
	if err != nil {
		return errors.Annotate(err, "servo has ccd cr50").Err()
	}
	ccdCr50 := "ccd_cr50"
	if s != ccdCr50 {
		return errors.Reason("servo has ccd cr50: servo typpe is %q does not match %q", s, ccdCr50).Err()
	}
	return nil
}

func init() {
	execs.Register("servo_servod_port_present", servoVerifyPortNumberExec)
	execs.Register("is_servo_v4", servoVerifyV4Exec)
	execs.Register("is_servo_v4_type_c", servoVerifyV4TypeCExec)
	execs.Register("is_servo_v3", servoVerifyV3Exec)
	execs.Register("is_servo_micro", servoVerifyServoMicroExec)
	execs.Register("is_dual_setup", servoIsDualSetupExec)
	execs.Register("servo_has_ccd_cr50", servoHasCCDCr50Exec)
}
