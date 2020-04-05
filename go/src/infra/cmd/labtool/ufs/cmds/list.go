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

type list struct {
	subcommands.CommandRunBase
}

// ListCmd contains list command specification
var ListCmd = &subcommands.Command{
	UsageLine: "list <sub-command>",
	ShortDesc: "list all entries in the datastore.",
	LongDesc:  "list all entries in the datastore",
	CommandRun: func() subcommands.CommandRun {
		c := &list{}
		return c
	},
}

type listApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *list) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&listApp{*d}, args)
}

// ListCommands lists all the subcommands under list
func (c listApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		machines.ListMachinesCmd,
		racks.ListRacksCmd,
	}
}

// ListName is cli.Application interface implementation
func (c listApp) ListName() string {
	return "list"
}
