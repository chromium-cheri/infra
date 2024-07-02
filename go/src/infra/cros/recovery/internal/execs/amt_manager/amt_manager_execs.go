// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package amt_manager contains execs used by the AMTManager peripheral.
package amt_manager

import (
	"context"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// setStateBrokenExec sets state as BROKEN.
func setStateBrokenExec(ctx context.Context, info *execs.ExecInfo) error {
	info.GetChromeos().GetAmtManager().State = tlw.AMTManager_BROKEN
	return nil
}

// setStateWorkingExec sets state as WORKING.\
func setStateWorkingExec(ctx context.Context, info *execs.ExecInfo) error {
	info.GetChromeos().GetAmtManager().State = tlw.AMTManager_WORKING
	return nil
}

func init() {
	execs.Register("amt_manager_state_broken", setStateBrokenExec)
	execs.Register("amt_manager_state_working", setStateWorkingExec)
}
