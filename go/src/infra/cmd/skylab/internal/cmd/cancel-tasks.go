// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"fmt"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"

	"infra/cmd/skylab/internal/site"
)

// cancelTasks subcommand.
var CancelTasks = &subcommands.Command{
	UsageLine: "cancel-tasks [-task-id TASK_ID...] [-tag TAG...]",
	ShortDesc: "cancel pending or running tasks",
	LongDesc:  `Cancel pending or running tasks.`,
	CommandRun: func() subcommands.CommandRun {
		c := &cancelTasksRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.outputJSON, "output-json", false, "Format output as JSON.")
		c.Flags.Var(flag.StringSlice(&c.taskIds), "task-id", "Swarming task ids for locating tests to cancel. May be specified multiple times.")
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Tasks that match all these tags will be cancelled. Task-id and tag cannot be both specified. May be specified multiple times.")
		c.Flags.BoolVar(&c.yes, "yes", false, "Skip interactive prompt.")
		return c
	},
}

type cancelTasksRun struct {
	subcommands.CommandRunBase
	authFlags  authcli.Flags
	envFlags   envFlags
	outputJSON bool
	taskIds    []string
	tags       []string
	yes        bool
}

func (c *cancelTasksRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *cancelTasksRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(c.taskIds) == 0 && len(c.tags) == 0 {
		return NewUsageError(c.Flags, "missing task ID or task tags")
	}

	if len(c.taskIds) > 0 && len(c.tags) > 0 {
		return NewUsageError(c.Flags, "Cannot specify -task-id and -tag together")
	}

	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)

	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	var originalTasks []*swarming.SwarmingRpcsTaskResult
	if len(c.taskIds) > 0 {
		if originalTasks, err = getSwarmingResultsForIds(ctx, c.taskIds, s); err != nil {
			return err
		}
	} else {
		if originalTasks, err = getSwarmingResultsForTags(ctx, s, c.tags, false); err != nil {
			return err
		}
	}

	printTaskInfo(originalTasks, showTaskLimit, "cancel", siteEnv)
	if answer := prompt(fmt.Sprintf("Do you want to cancel %d tasks? [y/N] > ", len(originalTasks))); !answer {
		return errors.New("user cancelled")
	}

	for _, r := range originalTasks {
		ID := r.TaskId
		cancelTask := func() error {
			var err error
			// TODO(akeshet): Ensure that killing a task also kills child tasks,
			// so that this can be used for killing a suite all in one go with
			// a single cancel request.
			_, err = s.Task.Cancel(
				ID,
				&swarming.SwarmingRpcsTaskCancelRequest{KillRunning: true}).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, cancelTask); err != nil {
			return err
		}
	}
	return nil
}
