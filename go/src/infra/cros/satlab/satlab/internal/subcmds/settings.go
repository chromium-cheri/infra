// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package subcmds contains functionality around subcommands of Satlab CLI.
package subcmds

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"infra/cros/satlab/common/site"
	"infra/cros/satlab/satlab/internal/settings"
)

// settingsBase is a placeholder command for containers command.
type settingsBase struct {
	subcommands.CommandRunBase
}

// SettingsCmd contains the usage and implementation for the settings command.
var SettingsCmd = &subcommands.Command{
	UsageLine: "settings <sub-command>",
	ShortDesc: `User settings`,
	CommandRun: func() subcommands.CommandRun {
		c := &settingsBase{}
		return c
	},
}

// settingsApp is an application for the settings commands.
type settingsApp struct {
	cli.Application
}

// GetName fulfills the cli.Application interface's method call which lets us print the correct usage
// alternatively we could define another Application with the `satlab get` name like in the subcommands
// https://github.com/maruel/subcommands/blob/main/sample-complex/ask.go#L13
func (c settingsApp) GetName() string {
	return fmt.Sprintf("%s settings", site.AppPrefix)
}

// Run transfers control to a subcommand.
func (c *settingsBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	ret := subcommands.Run(&settingsApp{*d}, args)
	return ret
}

// GetCommands lists the available subcommands.
func (c settingsApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		settings.GetSettings,
		settings.SetSetting,
	}
}
