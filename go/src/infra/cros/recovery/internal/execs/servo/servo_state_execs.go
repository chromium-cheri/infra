// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"strings"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

// setServoStateExec sets the servo state of the servo of the DUT from the actionArgs argument.
//
// @actionArgs: the list of the string that contains the servo state information.
// It should only contain one string in the format of: "state:x"
// x must be all capatalized and matched one of the record in the predefined servo state.
func setServoStateExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	stateMap := execs.ParseActionArgs(ctx, actionArgs, ":")
	if len(stateMap) != 1 {
		return errors.Reason("set servo state: the number of arguments in the actionArgs is wrong, expect 1, but got %v", len(stateMap)).Err()
	}
	servoStateString := stateMap["state"]
	if servoStateString != strings.ToUpper(servoStateString) {
		return errors.Reason("set servo state: the servo state string is in wrong format").Err()
	}
	log.Info(ctx, "Set servo state to be: %s", servoStateString)
	args.DUT.ServoHost.Servo.State = tlw.ServoState(servoStateString)
	return nil
}

func init() {
	execs.Register("servo_set_servo_state", setServoStateExec)
}
