// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut

import (
	"fmt"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"infra/cmdsupport/cmdlib"
	"infra/cros/satlab/common/dut"
	"infra/cros/satlab/common/utils/executor"
)

// CCDOpenCmd is the ccdopen placeholder command.
var CCDOpenCmd = &subcommands.Command{
	UsageLine: "dut [options ...]",
	ShortDesc: "Open CCD of Satlab DUT",
	CommandRun: func() subcommands.CommandRun {
		c := &ccdopenBase{}
		c.Flags.StringVar(&c.servoSerial, "servo-serial", "", "Servo Serial of DUT")
		return c
	},
}

// ccdopenBase holds the arguments that are needed for the 'satlab ccdopen dut' command.
type ccdopenBase struct {
	subcommands.CommandRunBase
	servoSerial string

	authFlags authcli.Flags

	dut.CcdOpenDUT
}

// Run attempts to open ccd of a DUT and returns an exit status.
func (c *ccdopenBase) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	fmt.Printf("ccdopen_dut_cmd.go: Run\n")
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

// InnerRun is the implementation of the delete command.
func (c *ccdopenBase) innerRun(a subcommands.Application, positionalArgs []string, env subcommands.Env) error {
	fmt.Printf("ccdopen_dut_cmd.go: innerRun\n")
	ctx := cli.GetContext(a, c, env)
	err := c.TriggerRun(ctx, &executor.ExecCommander{})
	return err
}
