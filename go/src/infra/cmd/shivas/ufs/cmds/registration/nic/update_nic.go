// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package nic

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufspb "infra/unifiedfleet/api/v1/proto"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsUtil "infra/unifiedfleet/app/util"
)

// UpdateNicCmd Update nic by given name.
var UpdateNicCmd = &subcommands.Command{
	UsageLine: "update-nic [Options...]",
	ShortDesc: "Update a nic by name",
	LongDesc:  cmdhelp.UpdateNicLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &updateNic{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.newSpecsFile, "f", "", cmdhelp.NicFileText)
		c.Flags.BoolVar(&c.interactive, "i", false, "enable interactive mode for input")
		c.Flags.StringVar(&c.machineName, "machine", "", "name of the machine to associate the nic")
		c.Flags.StringVar(&c.vlanName, "vlan", "", "name of the vlan to automatically assign the IP to nic")
		c.Flags.StringVar(&c.nicName, "name", "", "name of the nic to update")
		return c
	},
}

type updateNic struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	newSpecsFile string
	interactive  bool

	machineName string
	vlanName    string
	nicName     string
}

func (c *updateNic) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *updateNic) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})
	var nic ufspb.Nic
	if c.interactive {
		c.machineName = utils.GetNicInteractiveInput(ctx, ic, &nic, true)
	} else {
		if c.newSpecsFile != "" {
			if err = utils.ParseJSONFile(c.newSpecsFile, &nic); err != nil {
				return err
			}
		} else {
			c.parseArgs(&nic)
		}
	}
	nic.Name = ufsUtil.AddPrefix(ufsUtil.NicCollection, nic.Name)
	res, err := ic.UpdateNic(ctx, &ufsAPI.UpdateNicRequest{
		Nic:     &nic,
		Machine: c.machineName,
		Vlan:    c.vlanName,
	})
	if err != nil {
		return err
	}
	res.Name = ufsUtil.RemovePrefix(res.Name)
	utils.PrintProtoJSON(res)
	fmt.Printf("Successfully update nic %s\n", res.Name)
	if c.vlanName != "" {
		// Log the assigned IP
		if resp, err := ic.GetNicFull(ctx, &ufsAPI.GetNicFullRequest{
			Name: ufsUtil.AddPrefix(ufsUtil.NicCollection, res.Name),
		}); err == nil {
			fmt.Printf("Newly assigned ip for this nic is: %s\n", resp.GetDhcp().GetIp())
		}
	}
	return nil
}

func (c *updateNic) parseArgs(nic *ufspb.Nic) {
	nic.Name = c.nicName
}

func (c *updateNic) validateArgs() error {
	if c.newSpecsFile != "" {
		if c.interactive {
			return cmdlib.NewUsageError(c.Flags, "Wrong usage!!\nThe interactive & JSON mode cannot be specified at the same time.")
		}
	}
	if c.newSpecsFile == "" && !c.interactive {
		if c.nicName == "" {
			return cmdlib.NewUsageError(c.Flags, "Wrong usage!!\nNo mode ('-new-json-file' or '-interactive') is specified, so '-name' is required.")
		}
		if c.machineName == "" && c.vlanName == "" {
			return cmdlib.NewUsageError(c.Flags, "Wrong usage!!\nNo mode ('-new-json-file' or '-interactive') is specified, so one of ['-machine', '-vlan'] is required.")
		}
	}
	return nil
}
