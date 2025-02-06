// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package executors contains executors.
package executors

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/cros_test_runner/internal/commands"
)

// SSHTunnelExecutor represents executor for all ssh related commands.
type SSHTunnelExecutor struct {
	*interfaces.AbstractExecutor

	SSHTunnelCmd        *exec.Cmd
	SSHReverseTunnelCmd *exec.Cmd
}

func NewSSHTunnelExecutor() *SSHTunnelExecutor {
	absExec := interfaces.NewAbstractExecutor(SSHTunnelExecutorType)
	return &SSHTunnelExecutor{AbstractExecutor: absExec}
}

func (ex *SSHTunnelExecutor) ExecuteCommand(
	ctx context.Context,
	cmdInterface interfaces.CommandInterface) error {

	switch cmd := cmdInterface.(type) {
	case *commands.SSHStartTunnelCmd:
		return ex.sshStartTunnelExecution(ctx, cmd)
	case *commands.SSHStartReverseTunnelCmd:
		return ex.sshStartReverseTunnelExecution(ctx, cmd)
	case *commands.SSHStopTunnelsCmd:
		return ex.sshStopTunnelsExecution(ctx, cmd)
	default:
		return fmt.Errorf("command type %s is not supported by %s executor type", cmd.GetCommandType(), ex.GetExecutorType())
	}
}

// sshStopTunnelsExecution executes the ssh stop tunnels command.
func (ex *SSHTunnelExecutor) sshStopTunnelsExecution(
	ctx context.Context,
	cmd *commands.SSHStopTunnelsCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "Stop SSH Tunnels")
	defer func() { step.End(err) }()

	if ex.SSHTunnelCmd != nil {
		if err = ex.SSHTunnelCmd.Process.Signal(os.Interrupt); err != nil {
			logging.Infof(ctx, "Failed to stop SSH Tunnel: %s", err)
		}
	}

	if ex.SSHReverseTunnelCmd != nil {
		if err = ex.SSHReverseTunnelCmd.Process.Signal(os.Interrupt); err != nil {
			logging.Infof(ctx, "Failed to stop SSH Reverse Tunnel: %s", err)
		}
	}

	return err
}

// sshStartTunnelExecution executes the ssh start tunnel command.
func (ex *SSHTunnelExecutor) sshStartTunnelExecution(
	ctx context.Context,
	cmd *commands.SSHStartTunnelCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "Start SSH Tunnel")
	defer func() { step.End(err) }()

	writer := step.Log("SSH Tunnel")
	cmd.SSHTunnelPort = common.GetFreePort()
	ex.SSHTunnelCmd = exec.Command(
		"autossh",
		"-M",
		"0",
		"-o",
		"ServerAliveInterval=5",
		"-o",
		"ServerAliveCountMax=2",
		"-o",
		"UserKnownHostsFile=/dev/null",
		"-o",
		"StrictHostKeyChecking=no",
		"-tt",
		"-L",
		fmt.Sprintf("%d:localhost:%d", cmd.SSHTunnelPort, common.DutConnectionPort),
		fmt.Sprintf("root@%s", cmd.HostName),
		"-N",
	)

	go func() {
		if err := common.RunCommandWithCustomWriter(ctx, ex.SSHTunnelCmd, "Start SSH Tunnel", writer); err != nil {
			logging.Infof(ctx, "error during starting ssh tunnel: %s", err.Error())
		}
	}()

	if err = waitForConnection(cmd.SSHTunnelPort); err != nil {
		err = errors.Annotate(err, "Failed to connect to SSH Tunnel: ").Err()
		logging.Infof(ctx, "%s", err.Error())
	}

	return err
}

// sshStartTunnelExecution executes the ssh start tunnel command.
func (ex *SSHTunnelExecutor) sshStartReverseTunnelExecution(
	ctx context.Context,
	cmd *commands.SSHStartReverseTunnelCmd) error {

	var err error
	step, ctx := build.StartStep(ctx, "Start SSH Reverse Tunnel")
	defer func() { step.End(err) }()

	writer := step.Log("SSH Reverse Tunnel")
	cmd.SSHReverseTunnelPort = common.GetFreePort()
	ex.SSHReverseTunnelCmd = exec.Command(
		"autossh",
		"-M",
		"0",
		"-o",
		"ServerAliveInterval=5",
		"-o",
		"ServerAliveCountMax=2",
		"-o",
		"UserKnownHostsFile=/dev/null",
		"-o",
		"StrictHostKeyChecking=no",
		"-tt",
		"-R",
		fmt.Sprintf(
			"%d:localhost:%d",
			cmd.SSHReverseTunnelPort,
			cmd.CacheServerPort),
		fmt.Sprintf("root@%s", cmd.HostName),
		"-p",
		fmt.Sprint(common.DutConnectionPort),
		"-N",
	)

	go func() {
		if err := common.RunCommandWithCustomWriter(ctx, ex.SSHReverseTunnelCmd, "Start SSH Reverse Tunnel", writer); err != nil {
			logging.Infof(ctx, "error during starting ssh reverse tunnel: %s", err.Error())
		}
	}()

	return err
}

func waitForConnection(port uint16) error {
	var err error
	for st := time.Now(); time.Since(st) < time.Second*10; time.Sleep(time.Millisecond * 250) {
		conn, innerErr := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
		err = innerErr
		if err == nil {
			conn.Close()
			break
		}
	}

	return err
}
