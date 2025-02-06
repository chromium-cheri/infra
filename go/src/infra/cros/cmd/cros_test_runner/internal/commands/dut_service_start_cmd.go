// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/data"
)

type DutServiceStartCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	CacheServerAddress *labapi.IpEndpoint
	DutSSHAddress      *labapi.IpEndpoint

	// Updates
	DutServerAddress *labapi.IpEndpoint
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *DutServiceStartCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)

	default:
		return fmt.Errorf("stateKeeper '%T' is not supported by cmd type %s", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *DutServiceStartCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.HwTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, sk)
	case *data.LocalTestStateKeeper:
		err = cmd.updateHwTestStateKeeper(ctx, &sk.HwTestStateKeeper)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *DutServiceStartCmd) extractDepsFromHwTestStateKeeper(
	ctx context.Context,
	sk *data.HwTestStateKeeper) error {

	if sk.PrimaryDevice == nil || sk.PrimaryDevice.Dut == nil {
		return fmt.Errorf("cmd %q missing dependency: PrimaryDevice", cmd.GetCommandType())
	}
	primaryDut := sk.PrimaryDevice.GetDut()

	if primaryDut.GetCacheServer().GetAddress() == nil {
		return fmt.Errorf("cmd %q missing dependency: CacheServerAddress", cmd.GetCommandType())
	}
	cmd.CacheServerAddress = primaryDut.GetCacheServer().GetAddress()

	if primaryDut.GetChromeos().GetSsh() == nil {
		return fmt.Errorf("cmd %q missing dependency: DutSshAddress", cmd.GetCommandType())
	}
	cmd.DutSSHAddress = primaryDut.GetChromeos().GetSsh()

	return nil
}

func (cmd *DutServiceStartCmd) updateHwTestStateKeeper(
	ctx context.Context,
	sk *data.HwTestStateKeeper) error {

	if cmd.DutServerAddress != nil {
		sk.DutServerAddress = cmd.DutServerAddress
		crosDutTaskID := common.NewPrimaryDeviceIdentifier().GetCrosDutServer()
		if err := sk.Injectables.Set(crosDutTaskID, sk.DutServerAddress); err != nil {
			logging.Infof(ctx, "Cmd %q failed to upload %s", string(cmd.GetCommandType()), crosDutTaskID)
		}
	}

	return nil
}

func NewDutServiceStartCmd(executor interfaces.ExecutorInterface) *DutServiceStartCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(DutServiceStartCmdType, executor)
	cmd := &DutServiceStartCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
