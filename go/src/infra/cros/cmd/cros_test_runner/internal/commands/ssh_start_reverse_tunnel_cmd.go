// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
	"go.chromium.org/luci/common/errors"

	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/data"
)

type SSHStartReverseTunnelCmd struct {
	*interfaces.SingleCmdByExecutor

	// Deps
	HostName        string
	CacheServerPort uint16

	// Updates
	SSHReverseTunnelPort uint16
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *SSHStartReverseTunnelCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.LocalTestStateKeeper:
		err = cmd.extractDepsFromHwTestStateKeeper(ctx, sk)

	default:
		return fmt.Errorf("stateKeeper '%T' is not supported by cmd type %s", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *SSHStartReverseTunnelCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.LocalTestStateKeeper:
		err = cmd.updateLocalTestStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *SSHStartReverseTunnelCmd) extractDepsFromHwTestStateKeeper(
	ctx context.Context,
	sk *data.LocalTestStateKeeper) error {

	if sk.CacheServerAddress == nil || sk.CacheServerAddress.Port == 0 {
		return fmt.Errorf("cmd %q missing dependency: CacheServerAddress", cmd.GetCommandType())
	}
	cmd.CacheServerPort = uint16(sk.CacheServerAddress.Port)
	if sk.HostName == "" {
		return fmt.Errorf("cmd %q missing dependency: Hostname", cmd.GetCommandType())
	}
	cmd.HostName = sk.HostName

	return nil
}

func (cmd *SSHStartReverseTunnelCmd) updateLocalTestStateKeeper(
	ctx context.Context,
	sk *data.LocalTestStateKeeper) error {

	if cmd.SSHReverseTunnelPort != 0 {
		sk.DutCacheServerAddress = &labapi.IpEndpoint{
			Address: "localhost",
			Port:    int32(cmd.SSHReverseTunnelPort),
		}
	}

	return nil
}

func NewSSHStartReverseTunnelCmd(executor interfaces.ExecutorInterface) *SSHStartReverseTunnelCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(SSHStartReverseTunnelCmdType, executor)
	cmd := &SSHStartReverseTunnelCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
