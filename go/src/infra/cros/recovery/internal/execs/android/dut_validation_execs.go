// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package android

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
)

// hasAndroidDutBoardExec verifies that attached DUT provides board name.
func hasAndroidDutBoardExec(ctx context.Context, info *execs.ExecInfo) error {
	b := info.GetAndroid().GetBoard()
	log.Debugf(ctx, "Attached DUT board name: %q", b)
	if b != "" {
		return nil
	}
	return errors.Reason("attached dut board name is empty").Err()
}

// hasAndroidDutModelExec verifies that attached DUT provides model name.
func hasAndroidDutModelExec(ctx context.Context, info *execs.ExecInfo) error {
	m := info.GetAndroid().GetModel()
	log.Debugf(ctx, "Attached DUT model name: %q", m)
	if m != "" {
		return nil
	}
	return errors.Reason("attached dut model name is empty").Err()
}

// hasAndroidDutSerialNumberExec verifies that attached DUT has serial number.
func hasAndroidDutSerialNumberExec(ctx context.Context, info *execs.ExecInfo) error {
	s := info.GetAndroid().GetSerialNumber()
	log.Debugf(ctx, "Attached DUT serial number: %q", s)
	if s != "" {
		return nil
	}
	return errors.Reason("attached dut serial number is empty").Err()
}

// hasAndroidDutAssociatedHostExec verifies that attached DUT has associated host.
func hasAndroidDutAssociatedHostExec(ctx context.Context, info *execs.ExecInfo) error {
	h := info.GetAndroid().GetAssociatedHostname()
	log.Debugf(ctx, "Attached DUT associated host: %q", h)
	if h != "" {
		return nil
	}
	return errors.Reason("attached dut associated host is empty").Err()
}

func init() {
	execs.Register("android_dut_has_board_name", hasAndroidDutBoardExec)
	execs.Register("android_dut_has_model_name", hasAndroidDutModelExec)
	execs.Register("android_dut_has_serial_number", hasAndroidDutSerialNumberExec)
	execs.Register("android_dut_has_associated_host", hasAndroidDutAssociatedHostExec)
}
