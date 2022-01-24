// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros"
	"infra/cros/recovery/internal/log"
)

// servoIsV3Exec checks if the DUT's servo-host is version V3.
func servoIsV3Exec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if !strings.Contains(args.DUT.ServoHost.Name, "-servo") {
		return errors.Reason("servo is not v3").Err()
	}
	log.Info(ctx, `Using servo V3.`)
	return nil
}

const (
	labstationKeyWord = "labstation"
)

// servoHostIsLabstationExec confirms the servo host is a labstation
// TODO (yunzhiyu@): Revisit when we onboard dockers.
func servoHostIsLabstationExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	r := args.NewRunner(args.DUT.ServoHost.Name)
	board, err := cros.ReleaseBoard(ctx, r)
	if err != nil {
		return errors.Annotate(err, "servo host is labstation").Err()
	}
	if !strings.Contains(board, labstationKeyWord) {
		return errors.Reason("servo host is not labstation").Err()
	}
	return nil
}

// servoUsesServodContainerExec checks if the servo uses a servod-container.
func servoUsesServodContainerExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	if !IsContainerizedServoHost(ctx, args.DUT.ServoHost) {
		return errors.Reason("servo not using servod container").Err()
	}
	return nil
}

const (
	// ccdCr50ForServoType is part of the servo type string if the servo uses ccd cr50.
	ccdCr50ForServoType = "ccd_cr50"
)

// servoUsesTypeCExec checks if the servo is using type c by finding whether the servo is using ccd c50.
func servoUsesTypeCExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	servoHost := args.DUT.ServoHost
	if servoHost == nil || servoHost.Servo == nil {
		return errors.Reason("servo uses typc c: DUT's servohost or servo information is incomplete").Err()
	}
	servoTypeFromInv := args.DUT.ServoHost.Servo.Type
	if strings.Contains(servoTypeFromInv, ccdCr50ForServoType) {
		log.Info(ctx, "Servo using ccd cr50")
		return nil
	}
	return errors.Reason("servo doesn't use type c").Err()
}

func init() {
	execs.Register("servo_is_v3", servoIsV3Exec)
	execs.Register("servo_host_is_labstation", servoHostIsLabstationExec)
	execs.Register("servo_uses_servod_container", servoUsesServodContainerExec)
	execs.Register("servo_uses_type_c", servoUsesTypeCExec)
}
