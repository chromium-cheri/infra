// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmds

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"infra/cmd/labtool/ufs/subcmds/configuration"
	"infra/cmd/labtool/ufs/subcmds/registration/machines"
	"infra/cmd/labtool/ufs/subcmds/registration/racks"
)

type create struct {
	subcommands.CommandRunBase
}

// CreateCmd contains create command specification
var CreateCmd = &subcommands.Command{
	UsageLine: "create <sub-command>",
	ShortDesc: "Create an entry in the datastore.",
	LongDesc:  "Create an entry in the datastore",
	CommandRun: func() subcommands.CommandRun {
		c := &create{}
		return c
	},
}

type createApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *create) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&createApp{*d}, args)
}

// GetCommands lists all the subcommands under create
func (c createApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		machines.CreateMachinesCmd,
		racks.CreateRacksCmd,
		configuration.CreatePlatformsCmd,
	}
}

// GetName is cli.Application interface implementation
func (c createApp) GetName() string {
	return "create"
}
