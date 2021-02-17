// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/cli"
	"infra/cmd/crosfleet/internal/common"
)

var dutApplication = &cli.Application{
	Name:  "crosfleet dut",
	Title: "Interact with DUTs.",
	Commands: []*subcommands.Command{
		lease,
		release,
		subcommands.CmdHelp,
	},
}

var CmdDut = &subcommands.Command{
	UsageLine: "dut <subcommand>",
	ShortDesc: "interacts directly with DUTs in ChromeOS hardware labs",
	LongDesc: `Issues subcommands directly to DUTs.

Run 'crosfleet dut' to see list of all subcommands.`,
	CommandRun: func() subcommands.CommandRun {
		c := &dutCmdRun{}
		c.Init()
		return c
	},
}

type dutCmdRun struct {
	common.CommonFlags
}

func (c *dutCmdRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	return subcommands.Run(dutApplication, args)
}
