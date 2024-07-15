// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package amt_manager contains execs used by the AMTManager peripheral.
package amt_manager

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components/cros/amt"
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

// healthCheckExec checks if we can retrieve the power state.
func healthCheckExec(ctx context.Context, info *execs.ExecInfo) error {
	//TODO(josephsussman): Get these from somewhere else.
	client := amt.NewAMTClient("192.168.231.218", "admin", "P@ssword1")
	// b/353283943: Implement a more granular AMT health check.
	//
	// Use this as a health check for now, since it implicity verifies that we can
	// authenticate and get responses to our requests.
	_, err := client.GetPowerState(ctx)
	if err != nil {
		return errors.Annotate(err, "flex AMT is not healthy").Err()
	}
	return nil
}

func init() {
	execs.Register("amt_manager_state_broken", setStateBrokenExec)
	execs.Register("amt_manager_state_working", setStateWorkingExec)
	execs.Register("amt_manager_healthy", healthCheckExec)
}
