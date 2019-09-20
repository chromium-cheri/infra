// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"

	// "github.com/golang/protobuf/jsonpb"
	// "github.com/golang/protobuf/proto"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/cmd/skylab/internal/site"
)

// DutList subcommand: Get DUT inventory information
var DutList = &subcommands.Command{
	UsageLine: "dut-list [-pool] [-model] [-board] HOSTNAME",
	ShortDesc: "List hostnames of devices matching search criteria",
	LongDesc: `List hostnames of devices matching search criteria.

	Search criteria includes pool, model, board, servo_type`,
	CommandRun: func() subcommands.CommandRun {
		c := &dutListRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.board, "board", "", "board name")
		c.Flags.StringVar(&c.model, "model", "", "model name")
		c.Flags.StringVar(&c.pool, "pool", "", "pool name")
		c.Flags.StringVar(&c.servoType, "servo-type", "", "the type of servo")
		return c
	},
}

type dutListRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	board     string
	model     string
	pool      string
	servoType string
}

func (c *dutListRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), errors.Annotate(err, "dut-list").Err())
		return 1
	}
	return 0
}

func (c *dutListRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 0 {
		return NewUsageError(c.Flags, "unexpected positional argument.")
	}

	ctx := cli.GetContext(a, c, env)
	hc, err := newHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return err
	}
	e := c.envFlags.Env()
	ic := fleet.NewInventoryPRPCClient(&prpc.Client{
		C:       hc,
		Host:    e.AdminService,
		Options: site.DefaultPRPCOptions,
	})

	resp, err := listDuts(ctx, ic, c.board, c.model, c.pool, c.servoType)
	if err != nil {
		return err
	}

	for _, item := range resp.Items {
		fmt.Printf("%s\n", item.Hostname)
	}

	return nil
}

func listDuts(ctx context.Context, ic fleet.InventoryClient, board string, model string, pool string, servoType string) (*fleet.ListDutsResponse, error) {
	req := &fleet.ListDutsRequest{}
	req.Board = board
	req.Model = model
	req.Pool = pool
	req.ServoType = servoType
	resp, err := ic.ListDuts(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
