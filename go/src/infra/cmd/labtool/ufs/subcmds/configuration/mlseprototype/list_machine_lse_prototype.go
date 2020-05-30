// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package mlseprototype

import (
	"bufio"
	"fmt"
	"os"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/grpc/prpc"
	"infra/cmd/labtool/site"
	"infra/cmd/labtool/utils"
	"infra/cmdsupport/cmdlib"
	UfleetAPI "infra/unifiedfleet/api/v1/rpc"
	UfleetUtil "infra/unifiedfleet/app/util"
)

// ListMachinelsePrototypeCmd list all MachineLSEPrototypes.
var ListMachinelsePrototypeCmd = &subcommands.Command{
	UsageLine: "ls",
	ShortDesc: "list all MachineLSEPrototypes",
	LongDesc: `list all MachineLSEPrototypes
	
	./labtool mlsep ls -n 50
	Fetches 50 items

	./labtool mlsep ls
	Fetches 100 items
	`,
	CommandRun: func() subcommands.CommandRun {
		c := &listMachinelsePrototype{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.IntVar(&c.pageSize, "n", 100,
			`number of items to get. The service may return fewer than this value.If unspecified, at most 100 items will be returned.
The maximum value is 1000; values above 1000 will be coerced to 1000.`)
		return c
	},
}

type listMachinelsePrototype struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
	pageSize  int
}

func (c *listMachinelsePrototype) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *listMachinelsePrototype) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}
	ctx := cli.GetContext(a, c, env)
	hc, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	fmt.Printf("Using UnifiedFleet service %s\n", e.UnifiedFleetService)
	ic := UfleetAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.UnifiedFleetService,
		Options: site.DefaultPRPCOptions,
	})
	bw := bufio.NewWriter(os.Stdout)
	var pageToken string
	for {
		req := &UfleetAPI.ListMachineLSEPrototypesRequest{
			PageSize:  int32(c.pageSize),
			PageToken: pageToken,
		}
		res, err := ic.ListMachineLSEPrototypes(ctx, req)
		if err != nil {
			return err
		}
		for _, e := range res.MachineLSEPrototypes {
			e.Name = UfleetUtil.RemovePrefix(e.Name)
			err = utils.PrintProtoJSON(bw, e)
			if err != nil {
				return err
			}
			bw.Flush()
			fmt.Println()
		}
		pageToken = res.GetNextPageToken()
		nextPage, err := utils.GetNextPage(pageToken)
		if err != nil {
			return err
		}
		if !nextPage {
			return nil
		}
	}
}

func (c *listMachinelsePrototype) validateArgs() error {
	if c.Flags.NArg() == 0 {
		return nil
		//return cmdlib.NewUsageError(c.Flags, "Not in interactive mode and no asset tags are specified")
	}
	return nil
}
