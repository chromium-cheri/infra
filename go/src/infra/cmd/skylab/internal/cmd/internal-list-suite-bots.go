// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
)


var InternalListSuiteBots = &subcommands.Command{
	UsageLine: "internal-list-suite-bots SERVERNAME",
	ShortDesc: "list suite bots for a suite server",
	LongDesc: `List suite bots for a suite server. For internal use only.`,
	CommandRun: func() subcommands.CommandRun {
		c := &internalListSuiteBots{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.state, "state", "", "State of bots to list.")
		return c
	},
}

type internalListSuiteBots struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	state     string
}

func (c *internalListSuiteBots) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", progName, err)
		return 1
	}
	return 0
}

func (c *internalListSuiteBots) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) != 1 {
		return NewUsageError(c.Flags, "exactly one SERVERNAME must be provided")
	}

	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env(
	s, err := newSwarmingService(ctx, c.authFlags, e)
	servername := args[0]
	suitePool = 'ChromeOSSkylab-suite'
	suiteBots, err = getSuiteBots(ctx context.Context, s *swarming.Service, suitePool string, state string)
	if err != nil {
		return err
	}

	return nil
}

func getSuiteBots(ctx context.Context, s *swarming.Service, pool string, state string) (bots []string, err error) {
	req := &
}
