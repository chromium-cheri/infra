// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

// Package subcmds contains functionality around subcommands of Satlab CLI.
package subcmds

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/satlab/internal/testplan"
)

type testplanBase struct {
	subcommands.CommandRunBase
}

var TestplanCmd = &subcommands.Command{
	UsageLine: "testplan <sub-command>",
	ShortDesc: `Testplan details (Android desktop only)`,
	CommandRun: func() subcommands.CommandRun {
		c := &testplanBase{}
		return c
	},
}

type testplanApp struct {
	cli.Application
}

// GetName fulfills the cli.Application interface's method call which lets us print the correct usage
// alternatively we could define another Application with the `satlab get` name like in the subcommands
// https://github.com/maruel/subcommands/blob/main/sample-complex/ask.go#L13
func (c testplanApp) GetName() string {
	return fmt.Sprintf("%s testplan", site.AppPrefix)
}

// Run transfers control to a subcommand.
func (c *testplanBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	d := a.(*cli.Application)
	ret := subcommands.Run(&testplanApp{*d}, args)
	return ret
}

// GetCommands lists the available subcommands.
func (c testplanApp) GetCommands() []*subcommands.Command {
	return []*subcommands.Command{
		subcommands.CmdHelp,
		testplan.TestplanCmd,
	}
}
