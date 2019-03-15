// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
)

// RemoveDuts subcommand: RemoveDuts a DUT from a drone.
var RemoveDuts = &subcommands.Command{
	UsageLine: "remove-duts [-drone DRONE] [-delete] [DUT...]",
	ShortDesc: "remove DUTs from a drone",
	LongDesc: `Remove DUTs from a drone

-reason is required. (reason is currently unused: crbug/934067).

If -drone is given, check that the DUTs are currently assigned to that
drone.  Otherwise, the DUTs are removed from whichever drone they are
currently assigned to.

Removing DUTs from a drone stops the DUTs from being able to run tasks.
Setting -delete deletes the DUTs from the inventory entirely.`,
	CommandRun: func() subcommands.CommandRun {
		c := &removeDutsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.server, "drone", "", "Drone to remove DUTs from.")
		c.Flags.StringVar(&c.reason, "reason", "", `Reason the DUT is being removed from drone.
Please include a bug reference, especially if the DUT should be added
back in the future.`)
		c.Flags.BoolVar(&c.delete, "delete", false, "Delete DUT from inventory.")
		return c
	},
}

type removeDutsRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	server    string
	delete    bool
	reason    string
}

func (c *removeDutsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *removeDutsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.Flags.NArg() == 0 {
		return errors.New("must specify at least 1 DUT")
	}
	if c.reason == "" {
		return errors.New("-reason is required")
	}

	req := &fleet.RemoveDutsFromDronesRequest{
		Removals: make([]*fleet.RemoveDutsFromDronesRequest_Item, c.Flags.NArg()),
	}
	for i, dut := range c.Flags.Args() {
		req.Removals[i] = &fleet.RemoveDutsFromDronesRequest_Item{DutHostname: dut, DroneHostname: c.server}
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

	removalResp, err := ic.RemoveDutsFromDrones(ctx, req)
	if err != nil {
		return err
	}

	deleteResp := &fleet.DeleteDutsResponse{}
	if c.delete {
		deleteResp, err = ic.DeleteDuts(ctx, &fleet.DeleteDutsRequest{Hostnames: c.Flags.Args()})
		if err != nil {
			return err
		}
	}

	if removalResp.Url == "" && deleteResp.ChangeUrl == "" {
		fmt.Fprintln(a.GetOut(), "No DUTs modified\n")
		return nil
	}

	w := a.GetOut()
	if removalResp.Url != "" {
		fmt.Fprintf(w, "DUT removal from drone: %s\n", removalResp.Url)
	}
	if deleteResp.ChangeUrl != "" {
		fmt.Fprintf(w, "DUT deletion: %s\n", deleteResp.ChangeUrl)
	}
	printRemovals(w, removalResp, deleteResp)
	return nil
}

// printRemovals prints a table of DUT removal actions.
//
// This function prints the name of the drone a DUT was remoed from, if any and
// whether the DUT was deleted from inventory.
func printRemovals(w io.Writer, removalResp *fleet.RemoveDutsFromDronesResponse, deleteResp *fleet.DeleteDutsResponse) (err error) {
	t := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	defer func() {
		err = t.Flush()
	}()

	deletedIDs := stringset.NewFromSlice(deleteResp.GetIds()...)
	allIDs := stringset.NewFromSlice(deleteResp.GetIds()...)
	oldDrones := make(map[string]string)
	for _, r := range removalResp.Removed {
		allIDs.Add(r.DutId)
		oldDrones[r.DutId] = r.DroneHostname
	}

	fmt.Fprintln(t, "DUT ID\tRemoved from drone\tDeleted?")
	for id := range allIDs {
		fmt.Fprintf(t, "%s\t%s", id, oldDrones[id])
		if deletedIDs.Has(id) {
			fmt.Fprintf(t, "\tyes")
		} else {
			fmt.Fprintf(t, "\tno")
		}
		fmt.Fprintf(t, "\n")
	}
	return nil
}
