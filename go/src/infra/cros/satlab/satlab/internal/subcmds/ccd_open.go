// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package subcmds

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"

	"infra/cros/satlab/common/site"
	"infra/cros/satlab/satlab/internal/components/dut"
)

// ccdopenBase is a placeholder command for "ccdopen".
type ccdopenBase struct {
	subcommands.CommandRunBase
}

// CCDOpenCmd contains the usage and implementation for the ccdopen command.
var CCDOpenCmd = &subcommands.Command{
	UsageLine: "ccdopen <sub-command>",
	ShortDesc: `Opens CCD`,
	CommandRun: func() subcommands.CommandRun {
		c := &ccdopenBase{}
		return c
	},
}

// ccdopenApp is an application for the CCDOpen commands. Control is transferred here
// when consuming the "CCDOpen" subcommand.
type ccdopenApp struct {
	cli.Application
}

// GetName fulfills the cli.Application interface's method call which lets us print the correct usage
// alternatively we could define another Application with the `satlab ccdopen` name like in the subcommands
// https://github.com/maruel/subcommands/blob/main/sample-complex/ask.go#L13
func (c ccdopenApp) GetName() string {
	fmt.Printf("CcdopenName\n")
	return fmt.Sprintf("%s ccdopen", site.AppPrefix)
}

// Run transfers control to a subcommand.
func (c *ccdopenBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	fmt.Printf("infra/go/src/infra/cros/satlab/satlab/internal/subcmds/ccd_open.go Run\n")
	d := a.(*cli.Application)
	ret := subcommands.Run(&ccdopenApp{*d}, args)
	return ret
}

// GetCommands lists the available subcommands.
func (c ccdopenApp) GetCommands() []*subcommands.Command {
	fmt.Printf("CcdopenCommands\n")
	return []*subcommands.Command{
		subcommands.CmdHelp,
		dut.CCDOpenCmd,
	}
}
