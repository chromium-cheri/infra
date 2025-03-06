// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	apipb "go.chromium.org/luci/swarming/proto/api_v2"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/site"
	"go.chromium.org/infra/fleetconsole/internal/swarmingclient"
)

// PingSwarmingCommand pings Swarming, via the Console UI server by default.
var PingSwarmingCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "ping-swarming [options...]",
	ShortDesc: "ping Swarming through a fleet console instance",
	LongDesc:  "Ping Swarming through a fleet console instance",
	CommandRun: func() subcommands.CommandRun {
		c := &pingSwarmingCommand{}
		c.Init()
		c.Flags.StringVar(&c.mode, "mode", "default", `how to ping Swarming {"default", "direct"}`)
		return c
	},
}

type pingSwarmingCommand struct {
	site.Subcommand
	// Possible modes are:
	// 1) "default"   <- default, through console server.
	// 2) "direct"    <- ping Swarming without an intermediary.
	mode string
}

// Run is the main entrypoint to the ping.
func (c *pingSwarmingCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *pingSwarmingCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Annotate(err, "ping").Err()
	}
	switch c.mode {
	case "default":
		client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Second)
		if err != nil {
			return errors.Annotate(err, "ping (default)").Err()
		}
		resp, err := client.PingSwarming(ctx, &fleetconsolerpc.PingSwarmingRequest{})
		if err != nil {
			return errors.Annotate(err, "ping (default)").Err()
		}
		showProto(a.GetOut(), resp)
		return errors.Annotate(err, "ping (default)").Err()
	case "direct":
		client, err := swarmingClient(ctx, swarmingclient.SwarmingProdURL, c.AuthFlags)
		if err != nil {
			return errors.Annotate(err, "ping (direct)").Err()
		}

		start := float64(time.Now().Unix())
		resp, err := client.CountTasks(ctx, start, apipb.StateQuery_QUERY_ALL, []string{})
		if err != nil {
			return errors.Annotate(err, "ping (direct)").Err()
		}
		showProto(a.GetOut(), resp)
		return nil
	}
	return fmt.Errorf("bad mode %q", c.mode)
}
