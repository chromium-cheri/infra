// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"

	testapi "go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/data"
)

// PostProcessRunActivitiesCmd represents post process run activities cmd.
type PostProcessRunActivitiesCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	RunActivitiesRequest *testapi.RunActivitiesRequest

	// Return
	RunActivitiesResponse *testapi.RunActivitiesResponse
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *PostProcessRunActivitiesCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *PostProcessRunActivitiesCmd) extractDepsFromHwTestStateKeeper(
	ctx context.Context,
	sk *data.HwTestStateKeeper) error {

	if sk.CftTestRequest == nil || sk.CftTestRequest.GetPrimaryDut().GetProvisionState().GetSystemImage().GetSystemImagePath() == nil {
		return fmt.Errorf("Cmd %q missing dependency: OsImagePath", cmd.GetCommandType())
	}
	return nil
}

func NewPostProcessRunActivitiesCmd(executor interfaces.ExecutorInterface) *PostProcessRunActivitiesCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(ProvisonInstallCmdType, executor)
	cmd := &PostProcessRunActivitiesCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
