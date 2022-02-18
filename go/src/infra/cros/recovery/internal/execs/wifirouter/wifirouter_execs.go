// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package wifirouter

import (
	"context"
	"strings"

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

func matchWifirouterBoardAndModelExec(ctx context.Context, info *execs.ExecInfo) error {
	argsMap := info.GetActionArgs(ctx)
	if wifiRouterHost, err := activeHost(info.RunArgs); err != nil {
		return errors.Annotate(err, "match wifirouter board and model").Err()
	} else {
		for _, boardModel := range argsMap.AsStringSlice(ctx, "board-model-list") {
			boardModelList := strings.Split(boardModel, "-")
			if len(boardModelList) != 2 {
				return errors.Reason("not a valid list for board-model-list %q, Example: board-model-list:gale-gale,brya-*,*-tomato", info.ActionArgs).Err()
			}
			board := strings.TrimSpace(boardModelList[0])
			model := strings.TrimSpace(boardModelList[1])
			if (board == "*" || board == wifiRouterHost.GetBoard()) && (model == "*" || model == wifiRouterHost.GetModel()) {
				return nil
			}
		}
	}
	return errors.Reason("wifirouter %q board model not matching any in board-model-list %q", info.RunArgs.ResourceName, info.ActionArgs).Err()
}

func init() {
	execs.Register("wifirouter_state_broken", setStateBrokenExec)
	execs.Register("wifirouter_state_working", setStateWorkingExec)
	execs.Register("is_wifirouter_board_model_matching", matchWifirouterBoardAndModelExec)
}
