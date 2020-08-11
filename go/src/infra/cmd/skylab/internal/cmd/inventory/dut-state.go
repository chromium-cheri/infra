// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package inventory

import (
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	skycmdlib "infra/cmd/skylab/internal/cmd/cmdlib"
	"infra/cmd/skylab/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/cros/dutstate"
)

// DutState subcommand: set and get dut_state of the DUT from UFS.
var DutState = &subcommands.Command{
	UsageLine: "dut-state [FLAGS...]",
	ShortDesc: "read state for a DUT",
	LongDesc:  `read DUT state for the DUT from UFS.`,
	CommandRun: func() subcommands.CommandRun {
		c := &dutStateRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		// blocked to prevent update the state for DUT
		// keeping for test purpose
		// c.Flags.StringVar(&c.state, "state", "", "provide new state for the DUT")
		return c
	},
}

type dutStateRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  skycmdlib.EnvFlags
	state     string
}

// Run implements the subcommands.CommandRun interface.
func (c *dutStateRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *dutStateRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return fmt.Errorf("Expected an args to provide host")
	}
	if len(args) > 1 {
		return fmt.Errorf("Unexpected args: %s", args)
	}
	host := skycmdlib.FixSuspiciousHostname(args[0])
	if host == "" {
		return fmt.Errorf("Please provide the host")
	}

	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env()
	o, err := c.authFlags.Options()
	if err != nil {
		return errors.Annotate(err, "Fail get Auth options").Err()
	}
	client, err := dut_state.NewClient(ctx, o, e.UFSService, site.DefaultPRPCOptions)
	if err != nil {
		return errors.Annotate(err, "Fail create DUT client").Err()
	}
	if c.state != "" {
		err := client.Update(ctx, host, c.state)
		if err != nil {
			fmt.Fprintf(a.GetOut(), "response from update => %v\n", err)
		}
	}
	i := client.Read(ctx, host)
	fmt.Fprintf(a.GetOut(), "\nState: %q updated at:%s \n\n", i.State, time.Unix(i.Time, 0))
	return nil
}
