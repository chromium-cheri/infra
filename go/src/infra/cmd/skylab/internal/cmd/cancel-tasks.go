// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"

	"infra/cmd/skylab/internal/site"
)

// cancelTasks subcommand.
var cancelTasks = &subcommands.Command{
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
		c.Flags.BoolVar(&c.dryRun, "dry-run", false, "Print tasks that would be cancelled, but don't actually cancel them.")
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
	dryRun     bool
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
		if originalTasks, err = getSwarmingResultsForTags(ctx, s, c.tags, c.includePassed); err != nil {
			return err
		}
	}

	printTaskInfo(originalTasks, siteEnv)
	if answer := prompt(fmt.Sprintf("Do you want to cancel %d tasks? [y/N] > ", len(originalTasks))); !answer {
		return errors.New("user cancelled")
	}

	originalIDs := make([]string, len(originalTasks))
	for i, r := range originalTasks {
		originalIDs[i] = r.TaskId
	}
	originalRequests, err := getSwarmingRequestsForIds(ctx, originalIDs, s)
	if err != nil {
		return err
	}

	newRequests, err := getNewRequests(originalIDs, originalRequests, siteEnv)
	if err != nil {
		return err
	}

	if c.dryRun {
		return dryRun(a, newRequests, siteEnv)
	}

	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	originalTocancelID := make(map[string]string)
	for id, r := range newRequests {
		resp, err := swarmingCreateTaskWithRetries(ctx, s, r)
		if err != nil {
			return errors.Annotate(err, fmt.Sprintf("cancel task %s", id)).Err()
		}
		originalTocancelID[id] = resp.TaskId
	}

	if c.outputJSON {
		return printJSONMap(a.GetOut(), originalTocancelID, siteEnv)
	}

	return printIDMap(a.GetOut(), originalTocancelID, siteEnv)
}

func printIDMap(w io.Writer, originalTocancelID map[string]string, siteEnv site.Environment) error {
	for originalID, cancelID := range originalTocancelID {
		fmt.Fprintf(w, "cancelning %s\tCreated Swarming task %s\n",
			originalID, swarmingTaskURL(siteEnv, cancelID))
	}

	return nil
}

func dryRun(a subcommands.Application, newRequests map[string]*swarming.SwarmingRpcsNewTaskRequest, siteEnv site.Environment) error {
	for id, r := range newRequests {
		fmt.Fprintf(a.GetOut(), "Would have cancel %s (%s)\n", swarmingTaskURL(siteEnv, id), r.Name)
	}
	return nil
}
