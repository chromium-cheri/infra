// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package racks

import (
	"fmt"
	"os"
	"text/tabwriter"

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

// CreateRacksCmd create racks in datastore.
var CreateRacksCmd = &subcommands.Command{
	UsageLine: "racks",
	ShortDesc: "create rack by asset tags",
	LongDesc: `create rack by asset tags.

Please note that the asset tags can be manually entered or scanned.`,
	CommandRun: func() subcommands.CommandRun {
		c := &createRacks{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.interactive, "interactive", false, "if enabling the interactive mode to scan asset tags for querying")
		return c
	},
}

type createRacks struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    site.EnvFlags
	interactive bool
}

func (c *createRacks) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *createRacks) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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
	fmt.Printf("Using Inventory and UnifiedFleet service %s\n", e)

	ic := UfleetAPI.NewRegistrationPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})

	racks := make([]*fleet.Rack, 3)
	racks[0] = &fleet.Rack{
		Id: &fleet.RackID{
			Value: "Rack-1",
		},
		Location: &fleet.Location{
			Lab:      "chromeos2",
			Aisle:    "2",
			Row:      "3",
			Rack:     "4",
			Shelf:    "5",
			Position: "6",
		},
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{
				Rpm: []*fleet.RPM{
					{
						Id: &fleet.RPMID{
							Value: "RPM-1",
						},
						Name:           "RPM-1",
						MacAddress:     "a2-3e-4d-5t",
						AvailablePorts: 5,
					},
					{
						Id: &fleet.RPMID{
							Value: "RPM-2",
						},
						Name:           "RPM-2",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
					},
				},
				Kvm: []*fleet.KVM{
					{
						Id: &fleet.KVMID{
							Value: "KVM-2",
						},
						Name:           "KVM-2",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
						Platform: &fleet.ChromePlatform{
							Id: &fleet.ChromePlatformID{
								Value: "ChromePlatform-1",
							},
							Manufacturer: "Google",
							Description:  "Google chrome Platform",
							VmSlots:      3,
						},
					},
				},
				Switches: []*fleet.Switch{
					{
						Id: &fleet.SwitchID{
							Value: "Switch-1",
						},
						Name:           "Switch-1",
						AvailablePorts: 3,
					},
				},
			},
		},
	}

	racks[1] = &fleet.Rack{
		Id: &fleet.RackID{
			Value: "Rack-2",
		},
		Location: &fleet.Location{
			Lab:      "chromeos2",
			Aisle:    "5",
			Row:      "6",
			Rack:     "7",
			Shelf:    "8",
			Position: "9",
		},
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{
				Rpm: []*fleet.RPM{
					{
						Id: &fleet.RPMID{
							Value: "RPM-22",
						},
						Name:           "RPM-22",
						MacAddress:     "a2-3e-4d-5t",
						AvailablePorts: 5,
					},
					{
						Id: &fleet.RPMID{
							Value: "RPM-33",
						},
						Name:           "RPM-33",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
					},
				},
				Kvm: []*fleet.KVM{
					{
						Id: &fleet.KVMID{
							Value: "KVM-22",
						},
						Name:           "KVM-22",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
						Platform: &fleet.ChromePlatform{
							Id: &fleet.ChromePlatformID{
								Value: "ChromePlatform-1",
							},
							Manufacturer: "Google",
							Description:  "Google chrome Platform",
							VmSlots:      3,
						},
					},
				},
				Switches: []*fleet.Switch{
					{
						Id: &fleet.SwitchID{
							Value: "Switch-22",
						},
						Name:           "Switch-22",
						AvailablePorts: 3,
					},
				},
			},
		},
	}

	racks[2] = &fleet.Rack{
		Id: &fleet.RackID{
			Value: "Rack-3",
		},
		Location: &fleet.Location{
			Lab:      "chromeos3",
			Aisle:    "25",
			Row:      "35",
			Rack:     "45",
			Shelf:    "55",
			Position: "65",
		},
		Rack: &fleet.Rack_ChromeRack{
			ChromeRack: &fleet.ChromeRack{
				Rpm: []*fleet.RPM{
					{
						Id: &fleet.RPMID{
							Value: "RPM-33",
						},
						Name:           "RPM-33",
						MacAddress:     "a2-3e-4d-5t",
						AvailablePorts: 5,
					},
					{
						Id: &fleet.RPMID{
							Value: "RPM-23",
						},
						Name:           "RPM-23",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
					},
				},
				Kvm: []*fleet.KVM{
					{
						Id: &fleet.KVMID{
							Value: "KVM-2",
						},
						Name:           "KVM-2",
						MacAddress:     "b34-3e-56h-5z",
						AvailablePorts: 3,
						Platform: &fleet.ChromePlatform{
							Id: &fleet.ChromePlatformID{
								Value: "ChromePlatform-1",
							},
							Manufacturer: "Google",
							Description:  "Google chrome Platform",
							VmSlots:      3,
						},
					},
				},
				Switches: []*fleet.Switch{
					{
						Id: &fleet.SwitchID{
							Value: "Switch-1",
						},
						Name:           "Switch-1",
						AvailablePorts: 3,
					},
				},
			},
		},
	}
	res, err := ic.CreateRacks(ctx, &UfleetAPI.RackList{
		Rack: racks,
	})

	printRackOutput(res)
	return nil
}

func (c *createRacks) validateArgs() error {
	if !c.interactive && c.Flags.NArg() == 0 {
		return nil
		//return cmdlib.NewUsageError(c.Flags, "Not in interactive mode and no asset tags are specified")
	}
	return nil
}

func printRackOutput(res *UfleetAPI.RackResponse) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	defer tw.Flush()
	passed := res.GetPassed()
	if len(passed) > 0 {
		fmt.Fprintln(tw, "\nSuccessful queries:")
		fmt.Fprintln(tw, "Asset Tag\t\tRack")
		for _, r := range passed {
			fmt.Fprintf(tw, "%s\t%s\n", r.GetRack().GetId(), r.GetRack().String())
		}
	} else {
		fmt.Fprintln(tw, "\nNo successful queries")
	}

	failed := res.GetFailed()
	if len(failed) > 0 {
		fmt.Fprintln(tw, "\nFailed queries:")
		fmt.Fprintln(tw, "Asset Tag\t\tRack\t\tError")
		for _, r := range failed {
			fmt.Fprintf(tw, "%s\t\t%s\t\t%s\n", r.GetRack().GetId(), r.GetRack().String(), r.GetErrorMsg())
		}
	} else {
		fmt.Fprintln(tw, "\nNo failed queries")
	}
}
