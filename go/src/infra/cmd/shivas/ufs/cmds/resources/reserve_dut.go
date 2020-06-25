// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package resources

import (
	"fmt"
	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"infra/cmd/shivas/site"
	"infra/cmd/shivas/swarming"
	"infra/cmd/shivas/utils"
)

type reserve struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags
}

// ReserveCmd contains reserve command specification
var ReserveCmd = &subcommands.Command{
	UsageLine: "reserve <sub-command>",
	ShortDesc: "set DUT to the reserved state",
	LongDesc: `Reserve DUT by hostname.
	./shivas reserve <dut_hostname>
	Set state as reserved to prevend scheduling futher tasks and tests to the DUT.
	Reserved DUT does not have expiration time and can be changed by scheduling verify task on it.`,
	CommandRun: func() subcommands.CommandRun {
		c := &reserve{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

// Run represent runner for reserve command
func (c *reserve) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
		return 1
	}
	return 0
}

func (c *reserve) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(args) == 0 {
		return errors.Reason("at least one hostname has to be provided").Err()
	}
	ctx := cli.GetContext(a, c, env)
	ctx = utils.SetupContext(ctx)
	creator, err := swarming.NewTaskCreator(ctx, &c.authFlags, c.envFlags)
	if err != nil {
		return err
	}

	successMap := make(map[string]*swarming.TaskInfo)
	errorMap := make(map[string]error)
	for _, host := range args {
		task, err := creator.ReserveDUT(ctx, host)
		if err != nil {
			errorMap[host] = err
		} else {
			successMap[host] = task
		}
	}
	if len(errorMap) > 0 {
		fmt.Fprintln(a.GetOut(), "\n### Failed to create ###")
		for host, err := range errorMap {
			fmt.Fprintf(a.GetOut(), "%s: %s\n", host, err.Error())
		}
	}
	if len(successMap) > 0 {
		fmt.Fprintf(a.GetOut(), "\n### Successful created Swarming tasks - %d ###\n", len(successMap))
		for host, task := range successMap {
			fmt.Fprintf(a.GetOut(), "%s: %s\n", host, task.TaskURL)
		}
		if len(successMap) > 1 {
			fmt.Fprintln(a.GetOut(), "\n### Batch tasks URL ###")
			fmt.Fprintln(a.GetOut(), creator.SessionTasksURL())
		}
	}
	return nil
}
