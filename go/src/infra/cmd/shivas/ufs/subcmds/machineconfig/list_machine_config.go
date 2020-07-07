// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package machineconfig

import (
	"context"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"

	"infra/cmd/shivas/cmdhelp"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/utils"
	"infra/cmdsupport/cmdlib"
	ufsAPI "infra/unifiedfleet/api/v1/rpc"
	ufsds "infra/unifiedfleet/app/model/datastore"
)

// ListMachineConfigCmd list all MachineLSEPrototype.
var ListMachineConfigCmd = &subcommands.Command{
	UsageLine: "machineconfig [Filters...]",
	ShortDesc: "List all machine configurations",
	LongDesc:  cmdhelp.ListMachineConfigLongDesc,
	CommandRun: func() subcommands.CommandRun {
		c := &listMachineConfig{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.IntVar(&c.pageSize, "n", 0, cmdhelp.ListPageSizeDesc)
		c.Flags.BoolVar(&c.json, "json", false, `print output in JSON format`)
		c.Flags.StringVar(&c.labFilter, "lab", "", "lab name to filter the results.\n"+
			"acs - ACS lab machine configurations\n"+
			"atl - ATL lab machine configurations\n"+
			"browser - Browser lab machine configurations")
		return c
	},
}

type listMachineConfig struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
	pageSize  int
	json      bool
	labFilter string
}

func (c *listMachineConfig) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *listMachineConfig) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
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
	if c.json {
		return utils.PrintListJSONFormat(ctx, ic, printMachineConfigs, c.json, int32(c.pageSize), ufsds.Lab+ufsds.FilterConditionSeparator+c.labFilter)
	}
	return utils.PrintListTableFormat(ctx, ic, printMachineConfigs, c.json, int32(c.pageSize), ufsds.Lab+ufsds.FilterConditionSeparator+c.labFilter)
}

func printMachineConfigs(ctx context.Context, ic ufsAPI.FleetClient, json bool, pageSize int32, pageToken, filter string) (string, error) {
	req := &ufsAPI.ListMachineLSEPrototypesRequest{
		PageSize:  pageSize,
		PageToken: pageToken,
		Filter:    filter,
	}
	res, err := ic.ListMachineLSEPrototypes(ctx, req)
	if err != nil {
		return "", err
	}
	if json {
		utils.PrintMachineLSEPrototypesJSON(res.MachineLSEPrototypes)
	} else {
		utils.PrintMachineLSEPrototypes(res.MachineLSEPrototypes)
	}
	return res.GetNextPageToken(), nil
}

func (c *listMachineConfig) validateArgs() error {
	if c.labFilter != "" {
		if c.labFilter != ufsds.ATL &&
			c.labFilter != ufsds.ACS &&
			c.labFilter != ufsds.Browser {
			return cmdlib.NewUsageError(c.Flags, "Please provide a correct filter\n"+
				"acs for ACS lab MachineLSEPrototypes\n"+
				"atl for ATL lab MachineLSEPrototypes\n"+
				"browser for Browser lab MachineLSEPrototytpes")
		}
	}
	return nil
}
