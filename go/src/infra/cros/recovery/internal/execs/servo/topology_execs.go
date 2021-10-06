// Copyright 2021 The Chromium OS Authors. All rights reserved. Use of
// this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// Verify that the root servo is enumerated/present on the host.
func isRootServoPresentExec(ctx context.Context, args *execs.RunArgs, actionArgs []string) error {
	readLine := args.GetReadLine(ctx, args.DUT.ServoHost.Name)
	var st ServoTopology
	if err := st.isGood(ctx, readLine, args); err != nil {
		return errors.Annotate(err, "is servo root present").Err()
	}
	log.Info(ctx, "is servo root present: success: servoSerial %q, servoType %q, servoHub %q", st.servoSerial, st.servoType, st.servoHub)
	return nil
}

func init() {
	execs.Register("servo_root_present", isRootServoPresentExec)
}
