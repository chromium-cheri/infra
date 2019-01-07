// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"text/tabwriter"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/flagx"
	"infra/cmd/skylab/internal/site"
)

// Remove subcommand: Remove a DUT from a drone.
var Remove = &subcommands.Command{
	UsageLine: "remove",
	ShortDesc: "Remove a DUT from a drone",
	LongDesc:  "Remove a DUT from a drone",
	CommandRun: func() subcommands.CommandRun {
		c := &removeRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.Var(flagx.NewCommaList(&c.duts), "duts", "DUTs to remove (comma separated list)")
		c.Flags.StringVar(&c.server, "drone", "", "(optional) drone to remove DUTs from")
		return c
	},
}

type removeRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	duts      []string
	server    string
}

func (c *removeRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *removeRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(c.duts) == 0 {
		return errors.New("must specify at least 1 DUT")
	}

	req := &fleet.RemoveDutsFromDronesRequest{
		Removals: make([]*fleet.RemoveDutsFromDronesRequest_Item, 0, len(c.duts)),
	}
	for _, dut := range c.duts {
		req.Removals = append(req.Removals, &fleet.RemoveDutsFromDronesRequest_Item{DutId: dut, DroneHostname: c.server})
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := httpClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	resp, err := ic.RemoveDutsFromDrones(ctx, req)
	if err != nil {
		return err
	}

	if len(resp.Removed) == 0 {
		fmt.Fprintln(a.GetOut(), "No DUTs removed")
		return nil
	}

	t := tabwriter.NewWriter(a.GetOut(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(t, "DUTs removed")
	fmt.Fprintln(t, "===============================================================================")
	fmt.Fprintln(t, "DUT ID\tDrone Hostname")
	for _, r := range resp.Removed {
		fmt.Fprintf(t, "%s\t%s\n", r.DutId, r.DroneHostname)
	}
	t.Flush()

	return nil
}
