// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resources

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	m "infra/cmd/labtool/ufs/subcmds/configuration/mlseprototype"
)

type machinelseprototype struct {
	subcommands.CommandRunBase
}

// MachinelseprototypeCmd contains machinelseprototype command specification
var MachinelseprototypeCmd = &subcommands.Command{
	UsageLine: "mlsep <sub-command>",
	ShortDesc: "crud operations for MachineLSEPrototype",
	LongDesc:  "Create/Update/List/Get/Delete operations for MachineLSEPrototype",
	CommandRun: func() subcommands.CommandRun {
		c := &machinelseprototype{}
		return c
	},
}

type machinelseprototypeApp struct {
	cli.Application
}

// Run implementing subcommands.CommandRun interface
func (c *machinelseprototype) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&machinelseprototypeApp{*d}, args)
}

// GetCommands lists all the subcommands under machinelseprototype
func (c machinelseprototypeApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		m.AddMachinelsePrototypeCmd,
		m.SetMachinelsePrototypeCmd,
		m.GetMachinelsePrototypeCmd,
		m.ListMachinelsePrototypeCmd,
		m.DeleteMachinelsePrototypeCmd,
	}
}

// GetName is cli.Application interface implementation
func (c machinelseprototypeApp) GetName() string {
	return "machinelseprototype"
}
