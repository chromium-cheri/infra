// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/internal/site"
	"infra/libs/skylab/swarming"
)

// ReleaseDuts subcommand: Release a DUT.
var ReleaseDuts = &subcommands.Command{
	UsageLine: "release-duts HOST...",
	ShortDesc: "release DUTs",
	LongDesc: `release DUTs.

This subcommand's behavior is subject to change without notice.
Do not build automation around this subcommand.`,
	CommandRun: func() subcommands.CommandRun {
		c := &releaseDutsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type releaseDutsRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
}

func (c *releaseDutsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *releaseDutsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.Flags.NArg() == 0 {
		return NewUsageError(c.Flags, "must specify at least 1 DUT")
	}
	hostnames := c.Flags.Args()

	ctx := cli.GetContext(a, c, env)
	h, err := newHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "failed to create http client").Err()
	}
	e := c.envFlags.Env()
	client, err := swarming.New(ctx, h, e.SwarmingService)
	if err != nil {
		return errors.Annotate(err, "failed to create Swarming client").Err()
	}

	cancelLeaseTask(ctx, a.GetOut(), client, hostnames)
	return nil
}

func cancelLeaseTask(ctx context.Context, w io.Writer, client *swarming.Client, hostnames []string) {
	for _, h := range hostnames {
		fmt.Fprintf(w, "canceling lease task for host: %s\n", h)
		err := cancelLeaseTaskForHost(ctx, w, client, h)
		if err != nil {
			fmt.Fprintf(w, "fail to cancel: %s\n", err.Error())
			continue
		}
	}
}

func cancelLeaseTaskForHost(ctx context.Context, w io.Writer, client *swarming.Client, h string) error {
	r, err := client.GetTasksForHost(ctx, h, 1)
	if err != nil {
		return err
	}
	if len(r) < 1 {
		return errors.New(fmt.Sprintf("no task is ever scheduled on host %s", h))
	}
	if r[0].State == "RUNNING" {
		err = client.CancelTask(ctx, r[0].TaskId)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "successfully kill task %s\n", r[0].TaskId)
	} else {
		fmt.Fprintf(w, "the current task %s is not in running state for host %s, skip cancel\n", r[0].TaskId, h)
	}
	return nil
}
