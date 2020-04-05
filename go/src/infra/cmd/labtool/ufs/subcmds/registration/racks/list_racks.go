// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package racks

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"

	"go.chromium.org/luci/grpc/prpc"
	"infra/cmd/labtool/site"
	"infra/cmd/labtool/utils"
	"infra/cmdsupport/cmdlib"

	UfleetAPI "infra/appengine/unified-fleet/api/v1"
)

// ListRacksCmd get all racks by given asset tags.
var ListRacksCmd = &subcommands.Command{
	UsageLine: "racks",
	ShortDesc: "list all racks in datastore",
	LongDesc:  `list all racks in datastore.`,

	CommandRun: func() subcommands.CommandRun {
		c := &listRacks{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.interactive, "interactive", false, "if enabling the interactive mode to scan asset tags for querying")
		return c
	},
}

type listRacks struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	interactive bool
}

func (c *listRacks) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *listRacks) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}

	tags := c.Flags.Args()
	if c.interactive {
		tags = append(tags, utils.GetInteractiveInput()...)
	}

	e := c.envFlags.Env()
	fmt.Printf("Using inventory and UnifiedFleet service  %s\n", e)

	ic := UfleetAPI.NewRegistrationPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	res, err := ic.ListRacks(ctx, &UfleetAPI.ListRacksRequest{})

	printRackOutput(res)
	return nil
}

func (c *listRacks) validateArgs() error {
	if !c.interactive && c.Flags.NArg() == 0 {
		return nil
		//return cmdlib.NewUsageError(c.Flags, "Not in interactive mode and no asset tags are specified")
	}
	return nil
}
