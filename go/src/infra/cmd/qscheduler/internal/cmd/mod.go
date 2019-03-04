// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/flag"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/cmd/qscheduler/internal/site"
)

// Mod subcommand: Modify a qscheduler pool.
var Mod = &subcommands.Command{
	UsageLine: "mod [-allow-preemption ALLOW] POOL_ID",
	ShortDesc: "Modify a qscheduler pool",
	LongDesc:  "Modify a qscheduler pool.",
	CommandRun: func() subcommands.CommandRun {
		c := &modRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.Var(flag.BoolSlice(&c.allowPreemption), "allow-preemption", "Allow preemption.")
		return c
	},
}

type modRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags

	allowPreemption []bool
}

// validate validates command line arguments.
func (c *modRun) validate(args []string) error {
	if len(args) == 0 {
		return errors.New("missing POOL_ID")
	}

	if len(args) > 1 {
		return errors.New("too many arguments")
	}

	if len(c.allowPreemption) > 1 {
		return errors.New("specify allow-preemption at most once")
	}

	return nil
}

func (c *modRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.validate(args); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		c.Flags.Usage()
		return 1
	}

	poolID := args[0]

	ctx := cli.GetContext(a, c, env)

	adminService, err := newAdminClient(ctx, &c.authFlags, &c.envFlags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create qsadmin client, due to error: %s\n", err.Error())
		return 1
	}

	req := &qscheduler.ModSchedulerPoolRequest{
		PoolId: poolID,
	}

	if len(c.allowPreemption) > 0 {
		req.DisablePreemption = &wrappers.BoolValue{Value: !c.allowPreemption[0]}
	}

	_, err = adminService.ModSchedulerPool(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to modify scheduler, due to error: %s\n", err.Error())
		return 1
	}

	fmt.Printf("Modified scheduler %s\n", poolID)

	return 0
}
