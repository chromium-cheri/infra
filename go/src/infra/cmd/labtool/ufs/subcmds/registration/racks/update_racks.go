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
	fleet "infra/libs/fleet/protos/go"
)

// UpdateRacksCmd update racks by given asset tags.
var UpdateRacksCmd = &subcommands.Command{
	UsageLine: "racks",
	ShortDesc: "update rack by asset tags",
	LongDesc: `update rack by asset tags.

Please note that the asset tags can be manually entered or scanned.`,
	CommandRun: func() subcommands.CommandRun {
		c := &updateRacks{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.interactive, "interactive", false, "if enabling the interactive mode to scan asset tags for querying")
		return c
	},
}

type updateRacks struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	interactive bool
}

func (c *updateRacks) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *updateRacks) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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

	racks := make([]*fleet.Rack, 1)
	racks[0] = &fleet.Rack{
		Id: &fleet.RackID{
			Value: "Rack-1",
		},
		Location: &fleet.Location{
			Lab:      "chromeos55",
			Aisle:    "25",
			Row:      "36",
			Rack:     "46",
			Shelf:    "56",
			Position: "66",
		},
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{
				Rpm: []*fleet.RPM{
					{
						Id: &fleet.RPMID{
							Value: "RPM-16",
						},
						Name:           "RPM-16",
						MacAddress:     "a2-3e-4d-5t6",
						AvailablePorts: 5,
					},
					{
						Id: &fleet.RPMID{
							Value: "RPM-26",
						},
						Name:           "RPM-26",
						MacAddress:     "b34-3e-56h-5z6",
						AvailablePorts: 3,
					},
				},
				Kvm: []*fleet.KVM{
					{
						Id: &fleet.KVMID{
							Value: "KVM-26",
						},
						Name:           "KVM-26",
						MacAddress:     "b34-3e-56h-5z6",
						AvailablePorts: 3,
						Platform: &fleet.ChromePlatform{
							Id: &fleet.ChromePlatformID{
								Value: "ChromePlatform-16",
							},
							Manufacturer: "Google6",
							Description:  "Google chrome Platform6",
							VmSlots:      3,
						},
					},
				},
				Switches: []*fleet.Switch{
					{
						Id: &fleet.SwitchID{
							Value: "Switch-16",
						},
						Name:           "Switch-16",
						AvailablePorts: 3,
					},
				},
			},
		},
	}
	res, err := ic.UpdateRacks(ctx, &UfleetAPI.RackList{
		Rack: racks,
	})

	printRackOutput(res)
	return nil
}

func (c *updateRacks) validateArgs() error {
	if !c.interactive && c.Flags.NArg() == 0 {
		return nil
		//return cmdlib.NewUsageError(c.Flags, "Not in interactive mode and no asset tags are specified")
	}
	return nil
}
