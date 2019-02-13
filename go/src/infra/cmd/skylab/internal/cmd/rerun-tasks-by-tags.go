// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"

	"infra/cmd/skylab/internal/site"
)

// RerunTasksByTags subcommand.
var RerunTasksByTags = &subcommands.Command{
	UsageLine: "rerun-tasks-by-tags [tag...]",
	ShortDesc: "create copies of tasks by given tags to run again",
	LongDesc:  `Create copies of tasks by given tags to run again.`,
	CommandRun: func() subcommands.CommandRun {
		c := &rerunTasksByTagsRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		return c
	},
}

type rerunTasksByTagsRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
}

func (c *rerunTasksByTagsRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *rerunTasksByTagsRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if c.Flags.NArg() == 0 {
		return NewUsageError(c.Flags, "missing tags")
	}
	tags := c.Flags.Args()
	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	originalRequests, err := getSwarmingRequestsForTags(ctx, tags, s)
	if err != nil {
		return err
	}

	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	for _, r := range originalRequests {
		newRequest, err := createRerunRequest(r, siteEnv)
		if err != nil {
			return errors.Annotate(err, fmt.Sprint("rerun task")).Err()
		}

		resp, err := s.Tasks.New(newRequest).Context(ctx).Do()
		if err != nil {
			return errors.Annotate(err, fmt.Sprint("rerun task")).Err()
		}
		fmt.Fprintf(a.GetOut(), "Rerunning %s\tCreated Swarming task %s\n", r.Name, swarmingTaskURL(siteEnv, resp.TaskId))
	}

	return nil
}

func getSwarmingRequestsForTags(ctx context.Context, tags []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskRequest, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	requests, err := s.Tasks.Requests().Tags(tags...).Context(ctx).Do()
	if err != nil {
		return nil, errors.Annotate(err, fmt.Sprint("Rerun tasks by tags ", tags)).Err()
	}
	return requests.Items, nil
}
