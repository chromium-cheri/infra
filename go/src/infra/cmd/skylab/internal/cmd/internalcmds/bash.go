// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internalcmds

import (
	"context"
	"fmt"
	"infra/cmd/skylab/internal/cmd/utils"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	skycmdlib "infra/cmd/skylab/internal/cmd/cmdlib"
	"infra/cmd/skylab/internal/site"
	"infra/cmdsupport/cmdlib"
	"infra/libs/skylab/swarming"
)

// BashCmd run arbitrary command on BOT.
var BashCmd = &subcommands.Command{
	UsageLine: "bash -host HOST commands...",
	ShortDesc: "run bash command on BOT",
	LongDesc: `Run bash command on BOT.

Please do not use this command unless you know what you're doing!`,
	CommandRun: func() subcommands.CommandRun {
		c := &bashRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.host, "host", "", "The host to run the command on.")
		return c
	},
}

type bashRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  skycmdlib.EnvFlags
	host      string
}

func (c *bashRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *bashRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	hasHost := c.host != ""
	if !hasHost {
		return fmt.Errorf("need host")
	}
	host := skycmdlib.FixSuspiciousHostname(c.host)
	if len(args) == 0 {
		return fmt.Errorf("need command")
	}
	command := args[0]

	ctx := cli.GetContext(a, c, env)
	h, err := cmdlib.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "failed to create http client").Err()
	}
	e := c.envFlags.Env()
	client, err := swarming.New(ctx, h, e.SwarmingService)
	if err != nil {
		return errors.Annotate(err, "failed to create Swarming client").Err()
	}

	b := utils.CommandTaskBuilder{
		Client:      client,
		Environment: &e,
		TaskName:    "bash_command",
		// TODO(gregorynisbet): is this right?
		CustomTags: []string{"task_name:bash_command"},
		// do we need /bin/sh or will /bin/bash work?
		Args:          []string{"/bin/bash", "-c", command},
		ExpirationSec: 60,
		Dimensions: map[string]string{
			"pool": "ChromeOSSkylab",
			// "id": fmt.Sprintf("crossk-%s", host),
			// consider slice for increased reliability
			"dut_name": host,
		},
		ExecutionTimeoutSec: 5400,
	}
	taskId, err := b.Run(ctx)
	if err == nil {
		fmt.Fprintf(a.GetOut(), "taskID! (%s)\n", taskId)
	} else {
		fmt.Fprintf(a.GetErr(), "failure! (%s)\n", err.Error())
	}
	return err
}

func scheduleRepairTaskForLater(ctx context.Context, creator *utils.TaskCreator, a subcommands.Application, leaseDuration time.Duration, host string) {
	// expirde time is time for lease + expiration time of lease_task + additional time for any delays
	expirationSec := int(leaseDuration.Seconds()) + 900
	id, err := creator.RepairTask(ctx, host, nil, expirationSec)
	if err == nil {
		fmt.Fprintf(a.GetOut(), "Created repair task %s\n", swarming.TaskURL(creator.Environment.SwarmingService, id))
	} else {
		fmt.Fprint(a.GetOut(), "Error: Repair task was not created\n")
	}
}
