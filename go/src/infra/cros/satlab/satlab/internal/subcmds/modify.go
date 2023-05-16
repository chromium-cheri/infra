// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package subcmds

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"

	"infra/cros/satlab/satlab/internal/components/dut"
	"infra/cros/satlab/satlab/internal/site"
)

// ModifyBase is the type for the add placeholder command.
type modifyBase struct {
	subcommands.CommandRunBase
}

// ModifyCmd is the add placeholder command.
var ModifyCmd = &subcommands.Command{
	UsageLine: "modify <sub-command>",
	CommandRun: func() subcommands.CommandRun {
		c := &modifyBase{}
		return c
	},
}

// ModifyApp is the placeholder application for the modify command.
type modifyApp struct {
	cli.Application
}

// GetName fulfills the cli.Application interface's method call which lets us print the correct usage
// alternatively we could define another Application with the `satlab get` name like in the subcommands
// https://github.com/maruel/subcommands/blob/main/sample-complex/ask.go#L13
func (c modifyApp) GetName() string {
	return fmt.Sprintf("%s modify", site.AppPrefix)
}

// Run transfers control to the add subcommands.
func (c *modifyBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	return subcommands.Run(&modifyApp{*d}, args)
}

// GetCommands lists the add subcommands.
func (c modifyApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		dut.ModifyDUTCmd,
	}
}
