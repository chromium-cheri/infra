// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	prpc "go.chromium.org/luci/grpc/prpc"

	"infra/cmdsupport/cmdlib"
	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/site"
)

// PingCommand pings the service.
var PingCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "ping [options...]",
	ShortDesc: "ping a fleet console instance",
	LongDesc:  "Ping a fleet console instance",
	CommandRun: func() subcommands.CommandRun {
		c := &pingCommand{}
		c.Init()
		return c
	},
}

type pingCommand struct {
	site.Subcommand
}

// Run is the main entrypoint to the ping.
func (c *pingCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	if err := c.innerRun(ctx, a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *pingCommand) innerRun(ctx context.Context, a subcommands.Application, args []string, env subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Annotate(err, "ping").Err()
	}
	var httpClient *http.Client
	if !c.CommonFlags.HTTP() {
		var err error
		httpClient, err = authenticatedClient(ctx, host, c.AuthFlags)
		if err != nil {
			return errors.Annotate(err, "ping").Err()
		}
	}
	prpcClient := &prpc.Client{
		C:    httpClient,
		Host: host,
		Options: &prpc.Options{
			Insecure:      c.CommonFlags.HTTP(),
			PerRPCTimeout: 30 * time.Second,
		},
	}
	consoleClient := fleetconsolerpc.NewFleetConsoleClient(prpcClient)
	resp, err := consoleClient.Ping(ctx, &fleetconsolerpc.PingRequest{})
	if err != nil {
		fmt.Fprintf(a.GetErr(), "%d\n", 1005)
		return errors.Annotate(err, "ping").Err()
	}
	_, err = showProto(a.GetOut(), resp)
	return errors.Annotate(err, "ping").Err()
}
