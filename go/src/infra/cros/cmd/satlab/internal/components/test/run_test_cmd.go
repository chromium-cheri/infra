// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package test

import (
	"fmt"

	"github.com/maruel/subcommands"

	"infra/cmdsupport/cmdlib"
)

// RunSuiteCmd is the implementation of the "satlab run suite" command.
var RunSuiteCmd = &subcommands.Command{
	UsageLine: "suite [options ...]",
	ShortDesc: "execute a test suite",
	CommandRun: func() subcommands.CommandRun {
		c := &runSuite{}
		registerRunSuiteFlags(c)
		return c
	},
}

// DeleteDUT holds the arguments that are needed for the delete DUT command.
type runSuite struct {
	runSuiteFlags
	// Satlab-specific fields, if any exist, go here.
}

// Run attempts to delete a DUT and returns an exit status.
func (c *runSuite) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the delete command.
func (c *runSuite) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {

	if c.board != "" && c.milestone != "" && c.build != "" {
		fmt.Printf("image: %s-local/R%s-%s \n", c.board, c.milestone, c.build)
	}

	fmt.Println("innerRUNNNNNN!")

	return nil

}
