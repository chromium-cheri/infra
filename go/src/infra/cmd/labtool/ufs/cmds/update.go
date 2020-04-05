// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/labtool/ufs/subcmds/registration/machines"
	"infra/cmd/labtool/ufs/subcmds/registration/racks"
)

type update struct {
	subcommands.CommandRunBase
}

// UpdateCmd contains update command specification
var UpdateCmd = &subcommands.Command{
	UsageLine: "update <sub-command>",
	ShortDesc: "update an entry in the datastore.",
	LongDesc:  "update an entry in the datastore",
	CommandRun: func() subcommands.CommandRun {
		c := &update{}
		return c
	},
}

type updateApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *update) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&updateApp{*d}, args)
}

// UpdateCommands lists all the subcommands under update
func (c updateApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		machines.UpdateMachinesCmd,
		racks.UpdateRacksCmd,
	}
}

// UpdateName is cli.Application interface implementation
func (c updateApp) UpdateName() string {
	return "update"
}
