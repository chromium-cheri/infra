// Copyright 2021 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"context"

	"go.chromium.org/infra/cros/recovery/internal/execs"
)

// @jordanmbeleg: Implementation to Follow (FDS)
func reportBrokenDutExec(ctx context.Context, info *execs.ExecInfo) error {
	return nil
}

func init() {
	execs.Register("dut_report_broken_event", reportBrokenDutExec)
}
