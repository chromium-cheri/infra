// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package state

import (
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/cros/dutstate"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
)

// DutStateCmd subcommand: set and get dut_state of the DUT from UFS.
var DutStateCmd = &subcommands.Command{
	UsageLine: "dut-state [FLAGS...]",
	ShortDesc: "read state for a DUT",
	LongDesc:  `read DUT state for the DUT from UFS.`,
	CommandRun: func() subcommands.CommandRun {
		c := &dutStateCmdRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.commonFlags.Register(&c.Flags)
		return c
	},
}

type dutStateCmdRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	commonFlags site.CommonFlags
	state       string
}

// Run implements the subcommands.CommandRun interface.
func (c *dutStateCmdRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *dutStateCmdRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return fmt.Errorf("Expected an args to provide host")
	}
	if len(args) > 1 {
		return fmt.Errorf("Unexpected args: %s", args)
	}

	if len(args) == 0 || args[0] == "" {
		return fmt.Errorf("Please provide the host")
	}
	host := args[0]

	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	ufsClient := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    c.envFlags.Env().UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})
	i := dutstate.Read(ctx, ufsClient, host)
	fmt.Fprintf(a.GetOut(), "%s: %s\n", host, i.State.String())
	if c.commonFlags.Verbose() {
		fmt.Fprintf(a.GetOut(), "Updated at:%s \n", time.Unix(i.Time, 0))
	}
	return nil
}
