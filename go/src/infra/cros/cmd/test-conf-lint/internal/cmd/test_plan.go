// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/common/errors"

	"infra/cmdsupport/cmdlib"
)

// TestPlan subcommand: Lint test plan.
var TestPlan = &subcommands.Command{
	UsageLine: "test-pplan [FLAGS...] INPUT_FILE",
	ShortDesc: "Lint Chrome OS test plan.",
	LongDesc:  `TODO FIXME`,
	CommandRun: func() subcommands.CommandRun {
		c := &testPlanRun{}
		c.Flags.BoolVar(&c.json, "json", false, "Parse intput file as JSON... FIXME")
		return c
	},
}

type testPlanRun struct {
	subcommands.CommandRunBase
	json bool
}

// Run implements the subcommands.CommandRun interface.
func (c *testPlanRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *testPlanRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	return errors.Reason("not implemented").Err()
}
