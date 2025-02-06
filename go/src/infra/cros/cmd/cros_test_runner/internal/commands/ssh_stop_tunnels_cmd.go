// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"infra/cros/cmd/common_lib/interfaces"
)

type SSHStopTunnelsCmd struct {
	*interfaces.SingleCmdByExecutor
}

func NewSSHStopTunnelsCmd(executor interfaces.ExecutorInterface) *SSHStopTunnelsCmd {
	singleCmdByExec := interfaces.NewSingleCmdByExecutor(SSHStopTunnelsCmdType, executor)
	cmd := &SSHStopTunnelsCmd{SingleCmdByExecutor: singleCmdByExec}
	cmd.ConcreteCmd = cmd
	return cmd
}
