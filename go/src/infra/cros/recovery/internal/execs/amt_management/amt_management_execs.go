// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package amt

import (
	"context"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// setStateBrokenExec sets state as BROKEN.
func setStateBrokenExec(ctx context.Context, info *execs.ExecInfo) error {
  info.GetChromeos().GetAmtManagementState().State = tlw.AmtManagement_BROKEN
  return nil
}

// setStateWorkingExec sets state as WORKING.\
func setStateWorkingExec(ctx context.Context, info *execs.ExecInfo) error {
  info.GetChromeos().GetAmtManagementState().State = tlw.AmtManagmenent_WORKING
  return nil
}

func init() {
  execs.Register("amt_management_state_broken", setStateBrokenExec)
  execs.Register("amt_management_state_working", setStateWorkingExec)
}
