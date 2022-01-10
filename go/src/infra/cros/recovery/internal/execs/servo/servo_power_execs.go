// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

const (
	// powerRestoreWaitTime is the time needed to wait for changing "servo_pd_role" label to be effective.
	powerRestoreWaitTime = 5 * time.Second
	// servodPdRoleCmd is the servod command for
	servodPdRoleCmd = "servo_pd_role"
	// servodPdRoleValueSnk is the one of the two values for servodPdRoleCmd
	// snk is the state that servo in normal mode and not passes power to DUT.
	servodPdRoleValueSnk = "snk"
	// servodPdRoleValueSrc is the one of the two values for servodPdRoleCmd
	// src is the state that servo in power delivery mode and passes power to the DUT.
	servodPdRoleValueSrc = "src"
)

// servoServodPdRoleToggleExec toggles the servod's "servo_pd_role" command from snk to src
// number of times based upon the actionArgs
//
// Ex. the actionArgs should be in the format of:
// ["toggle_times:x"]
func servoServodPdRoleToggleExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	pdRoleToggleMap := execs.ParseActionArgs(ctx, actionArgs, execs.DefaultSplitter)
	toggleTimes := pdRoleToggleMap.AsInt(ctx, "toggle_times")
	if toggleTimes <= 0 {
		return errors.Reason("servod pd role toggle: the passed number of toggle times in actionArgs is 0").Err()
	}
	if _, err := ServodCallSet(ctx, args, servodPdRoleCmd, servodPdRoleValueSnk); err != nil {
		log.Debug(ctx, "Error setting the servo_pd_role: %q", err.Error())
	}
	time.Sleep(time.Second)
	for i := 0; i < toggleTimes; i++ {
		log.Info(ctx, fmt.Sprintf(`Try setting "servo_pd_role" to %s, Attempt: %d`, servodPdRoleValueSrc, i+1))
		if _, err := ServodCallSet(ctx, args, servodPdRoleCmd, servodPdRoleValueSrc); err != nil {
			log.Debug(ctx, "Error setting the servo_pd_role: %q", err.Error())
		} else {
			// Waiting a few seconds as it can be change to snk if PD on servo has issue.
			time.Sleep(powerRestoreWaitTime)
		}
		pdRoleValue, err := servodGetString(ctx, args, servodPdRoleCmd)
		if err != nil {
			return errors.Annotate(err, "servod pd role toggle").Err()
		}
		if pdRoleValue == servodPdRoleValueSrc {
			break
		}
	}
	pdRoleValue, err := servodGetString(ctx, args, servodPdRoleCmd)
	if err != nil {
		return errors.Annotate(err, "servod pd role toggle").Err()
	}
	if pdRoleValue == servodPdRoleValueSnk {
		return errors.Reason("servod pd role toggle: cannot switch power delivery to the %s role", servodPdRoleValueSrc).Err()
	}
	// Restart servod to re-initialize servos.
	// In some cases if device did not receive power can block detection of servo components.
	if err := servodRestartActionExec(ctx, args, actionArgs); err != nil {
		return errors.Annotate(err, "servod pd role toggle").Err()
	}
	return nil
}

func init() {
	execs.Register("servo_servod_toggle_pd_role", servoServodPdRoleToggleExec)
}
