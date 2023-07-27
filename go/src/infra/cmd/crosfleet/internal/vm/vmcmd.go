// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package vm

import (
	"fmt"
	"infra/cmd/crosfleet/internal/common"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
)

const vmCmdName = "vm"

var vmApplication = &cli.Application{
	Name:  fmt.Sprintf("crosfleet %s", vmCmdName),
	Title: "Interact with VMs.",
	Commands: []*subcommands.Command{
		lease,
		leases,
		abandon,
		subcommands.CmdHelp,
	},
}

// CmdVm is the parent command for all `crosfleet vm <subcommand>` commands.
var CmdVm = &subcommands.Command{
	UsageLine: fmt.Sprintf("%s <subcommand>", vmCmdName),
	ShortDesc: "interacts directly with VMs in ChromeOS hardware labs",
	LongDesc: fmt.Sprintf(`Issues subcommands directly to VMs.

Run 'crosfleet %s' to see list of all subcommands.`, vmCmdName),
	CommandRun: func() subcommands.CommandRun {
		c := &vmCmdRun{}
		return c
	},
}

type vmCmdRun struct {
	subcommands.CommandRunBase
}

func (c *vmCmdRun) Run(a subcommands.Application, args []string, _ subcommands.Env) int {
	status := subcommands.Run(vmApplication, args)
	if status == 0 {
		common.WriteCrosfleetUIPromptStderr(args)
	}
	return status
}
