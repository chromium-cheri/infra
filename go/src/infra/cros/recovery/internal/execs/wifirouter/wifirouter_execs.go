// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package wifirouter

import (
	"context"
	"fmt"
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/tlw"
)

// setStateBrokenExec sets state as BROKEN.
func setStateBrokenExec(ctx context.Context, info *execs.ExecInfo) error {
	if h, err := activeHost(info.RunArgs); err != nil {
		return errors.Annotate(err, "set state broken").Err()
	} else {
		h.State = tlw.WifiRouterHost_BROKEN
	}
	return nil
}

// setStateWorkingExec sets state as WORKING.
func setStateWorkingExec(ctx context.Context, info *execs.ExecInfo) error {
	if h, err := activeHost(info.RunArgs); err != nil {
		return errors.Annotate(err, "set state working").Err()
	} else {
		h.State = tlw.WifiRouterHost_WORKING
	}
	return nil
}

func hasWifirouterStableVersionExec(ctx context.Context, info *execs.ExecInfo) error {
	//TODO this is local hardcode for wifi stable version. update needed when the new stable version is ready
	for _, routerHost := range info.RunArgs.DUT.WifiRouterHosts {
		if routerHost != nil && routerHost.GetName() == info.RunArgs.ResourceName {
			if routerHost.GetBoard() == "gale" && routerHost.GetModel() == "gale" {
				return nil
			} else {
				return errors.Reason(fmt.Sprintf("No Stable version for " + info.RunArgs.ResourceName + " board: " + routerHost.GetBoard() + ", model: " + routerHost.GetModel())).Err()
			}
		}
	}
	return errors.Reason(fmt.Sprintf("No Stable version for " + info.RunArgs.ResourceName)).Err()
}

func init() {
	execs.Register("wifirouter_state_broken", setStateBrokenExec)
	execs.Register("wifirouter_state_working", setStateWorkingExec)
	execs.Register("has_wifirouter_stable_version", hasWifirouterStableVersionExec)
}
