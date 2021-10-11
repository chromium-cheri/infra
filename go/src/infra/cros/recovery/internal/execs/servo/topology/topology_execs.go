// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of
// this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package topology

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// Verify that the root servo is enumerated/present on the host.
func isRootServoPresentExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	readLine := args.GetReadLine(ctx, args.DUT.ServoHost.Name)
	var servoTopology ServoTopology
	var connectedServo *ConnectedServo
	var err error
	if connectedServo, err = servoTopology.GetRootServo(ctx, readLine, args); err != nil {
		return errors.Annotate(err, "is root servo present").Err()
	}
	if !connectedServo.IsGood(ctx, readLine, args) {
		return errors.Reason("is servo root present: no good root servo found").Err()
	}
	log.Info(ctx, "is servo root present: success: servoSerial %q, servoType %q, servoHub %q", connectedServo.deviceSerial, connectedServo.deviceType, connectedServo.deviceHubPath)
	return nil
}

func init() {
	execs.Register("servo_root_present", isRootServoPresentExec)
}
