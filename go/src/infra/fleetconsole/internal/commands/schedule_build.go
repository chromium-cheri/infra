// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package commands contains the fleet console CLI.
package commands

import (
	"context"
	"time"

	"github.com/maruel/subcommands"

	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	"go.chromium.org/infra/fleetconsole/internal/site"
)

// ScheduleBuildCommand tries to ping the database.
var ScheduleBuildCommand *subcommands.Command = &subcommands.Command{
	UsageLine: "schedule-build [options...]",
	ShortDesc: "schedule a build",
	LongDesc:  "a build, schedule it",
	CommandRun: func() subcommands.CommandRun {
		c := &scheduleBuildCommand{}
		c.Init()
		return c
	},
}

type scheduleBuildCommand struct {
	site.Subcommand
}

// Run is the main entrypoint to pinging the DB.
func (c *scheduleBuildCommand) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	ctx := cli.GetContext(a, c, env)
	err := c.innerRun(ctx, a, args, env)
	return c.Done(ctx, err)
}

func (c *scheduleBuildCommand) innerRun(ctx context.Context, a subcommands.Application, _ []string, _ subcommands.Env) error {
	host, err := c.CommonFlags.Host()
	if err != nil {
		return errors.Fmt("schedule build - getting host: %w", err)
	}
	client, err := consoleClient(ctx, host, c.AuthFlags, c.CommonFlags.HTTP(), 30*time.Second)
	if err != nil {
		return errors.Fmt("schedule build - creating console client: %w", err)
	}
	resp, err := client.ScheduleBuild(ctx, &fleetconsolerpc.ScheduleBuildRequest{})
	if err != nil {
		return errors.Fmt("schedule build - calling ScheduleBuild: %w", err)
	}
	showProto(a.GetOut(), resp)
	return nil
}
