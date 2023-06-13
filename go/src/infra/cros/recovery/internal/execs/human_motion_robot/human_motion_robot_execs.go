// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package human_motion_robot

import (
	"context"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// setStateBrokenExec sets state as BROKEN.
func setStateBrokenExec(ctx context.Context, info *execs.ExecInfo) error {
	info.GetChromeos().GetHumanMotionRobot().State = tlw.HumanMotionRobot_BROKEN
	return nil
}

// setStateWorkingExec sets state as WORKING.
func setStateWorkingExec(ctx context.Context, info *execs.ExecInfo) error {
	info.GetChromeos().GetHumanMotionRobot().State = tlw.HumanMotionRobot_WORKING
	return nil
}

// setStateNotApplicableExec sets state as NOT_APPLICABLE.
func setStateNotApplicableExec(ctx context.Context, info *execs.ExecInfo) error {
	info.GetChromeos().GetHumanMotionRobot().State = tlw.HumanMotionRobot_NOT_APPLICABLE
	return nil
}

func init() {
	execs.Register("hmr_state_broken", setStateBrokenExec)
	execs.Register("hmr_state_working", setStateWorkingExec)
	execs.Register("hmr_state_not_applicable", setStateNotApplicableExec)
}
