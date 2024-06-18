// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

func servoSetDefaultMuxDirection(ctx context.Context, info *execs.ExecInfo) error {

	var direction = "dut_sees_usbkey"
	dolos := info.GetChromeos().GetDolos()
	if dolos != nil {
		direction = "servo_sees_usbkey"
		log.Debugf(ctx, "Found dolos setting mux to dut")
	}

	_, err := info.NewServod().Call(ctx, "set", info.GetExecTimeout(), "bottom_usb_mux_sel", direction)
	if err != nil {
		return errors.Annotate(err, "set actual mux").Err()
	}

	_, err = info.NewServod().Call(ctx, "set", info.GetExecTimeout(), "bottom_usb_mux_sel_at_poweron", direction)
	if err != nil {
		return errors.Annotate(err, "set default mux").Err()
	}

	return nil
}

func init() {
	execs.Register("servo_set_default_mux", servoSetDefaultMuxDirection)
}
