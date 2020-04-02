// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package registration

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
	fleet "infra/libs/fleet/protos/go"
)

// UpdateMachinesCmd update machines by given asset tags.
var UpdateMachinesCmd = &subcommands.Command{
	UsageLine: "machines",
	ShortDesc: "update machine by asset tags",
	LongDesc: `update machine by asset tags.

Please note that the asset tags can be manually entered or scanned.`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateMachines{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.interactive, "interactive", false, "if enabling the interactive mode to scan asset tags for querying")
		return c
	},
}

type updateMachines struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	interactive bool
}

func (c *updateMachines) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *updateMachines) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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
	fmt.Printf("Using inventory and UnifiedFleet service %s\n", e)

	ic := UfleetAPI.NewRegistrationPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	machines := make([]*fleet.Machine, 1)
	machines[0] = &fleet.Machine{
		Id: &fleet.MachineID{
			Value: "machine-test-3",
		},
		Location: &fleet.Location{
			Lab:      "chromeos2",
			Aisle:    "2",
			Row:      "3",
			Rack:     "4",
			Shelf:    "5",
			Position: "6",
		},
		Device: &fleet.Machine_ChromeosMachine{
			ChromeosMachine: &fleet.ChromeOSMachine{
				ReferenceBoard: "veyron-minnie",
				BuildTarget:    "chromebuild",
				Model:          "veyron-minnie",
				DeviceType:     2,
				GoogleCodeName: "chrome",
				MacAddress:     "a2-3e-4d-5t",
			},
		},
	}
	res, err := ic.UpdateMachines(ctx, &UfleetAPI.MachineList{
		Machine: machines,
	})

	printMachineOutput(res)
	return nil
}

func (c *updateMachines) validateArgs() error {
	if !c.interactive && c.Flags.NArg() == 0 {
		return nil
		//return cmdlib.NewUsageError(c.Flags, "Not in interactive mode and no asset tags are specified")
	}
	return nil
}
