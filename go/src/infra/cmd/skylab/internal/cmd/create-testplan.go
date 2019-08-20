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
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"

	"infra/cmd/skylab/internal/cmd/recipe"
	"infra/cmd/skylab/internal/site"
	"infra/libs/skylab/inventory"
	"infra/libs/skylab/request"
	"infra/libs/skylab/swarming"
	"infra/libs/skylab/worker"
)

// CreateTestPlan subcommand: create a test task.
var CreateTestPlan = &subcommands.Command{
	UsageLine: `create-test [FLAGS...] TEST_NAME [TEST_NAME...]`,
	ShortDesc: "create a test task",
	LongDesc: `Create a test task.

You must supply -pool, -image, and one of -board or -model.

This command does not wait for the task to start running.`,
	CommandRun: func() subcommands.CommandRun {
		c := &createTestPlanRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.createRunCommon.register(&c.Flags)
		c.Flags.StringVar(&c.parentTaskID, "parent-task-run-id", "", "For internal use only. Task run ID of the parent (suite) task to this test. Note that this must be a run ID (i.e. not ending in 0).")
		return c
	},
}

type createTestPlanRun struct {
	subcommands.CommandRunBase
	createRunCommon
	authFlags       authcli.Flags
	envFlags        envFlags
	parentTaskID    string
}

// validateArgs ensures that the command line arguments are
func (c *createTestPlanRun) validateArgs() error {
	if err := c.createRunCommon.validateArgs(c.Flags); err != nil {
		return err
	}

	if c.Flags.NArg() == 0 {
		return NewUsageError(c.Flags, "missing test name")
	}

	return nil
}

func (c *createTestPlanRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *createTestPlanRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}

	if c.buildBucket {
		return c.innerRunBB(a, args, env)
	}
	return c.innerRunSwarming(a, args, env)
}

func (c *createTestPlanRun) innerRunBB(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateForBB(); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env()

	keyvalMap, err := toKeyvalMap(c.keyvals)
	if err != nil {
		return err
	}

	recipeArg := recipe.Args{
		Board:                      c.board,
		Image:                      c.image,
		Model:                      c.model,
		Pool:                       c.pool,
		QuotaAccount:               c.qsAccount,
		TestNames:                  args,
		Timeout:                    time.Duration(c.timeoutMins) * time.Minute,
		Keyvals:                    keyvalMap,
		FreeformSwarmingDimensions: c.dimensions,
		AutotestTestArgs:           c.testArgs,
	}
	return buildbucketRun(ctx, recipeArg, e, c.authFlags, false, a.GetOut())
}

func (c *createTestPlanRun) validateForBB() error {
	// TODO(akeshet): support for all of these arguments, or deprecate them.
	if len(c.tags) > 0 {
		return errors.Reason("tags not yet supported in -bb mode").Err()
	}
	if c.parentTaskID != "" {
		return errors.Reason("parent task id not yet supported in -bb mode").Err()
	}
	if c.priority != defaultTaskPriority {
		return errors.Reason("nondefault priority not yet supported in -bb mode").Err()
	}
	if len(c.provisionLabels) != 0 {
		return errors.Reason("freeform provisionable labels not yet supported in -bb mode").Err()
	}
	return nil
}

func (c *createTestPlanRun) innerRunSwarming(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env()

	if c.Flags.NArg() > 1 {
		return errors.Reason("multiple tests in a single command only supported in -bb mode").Err()
	}

	taskName := c.Flags.Arg(0)

	keyvals, err := toKeyvalMap(c.keyvals)
	if err != nil {
		return err
	}

	cmd := worker.Command{
		TaskName:   taskName,
		ClientTest: c.client,
		Keyvals:    keyvals,
		TestArgs:   c.testArgs,
	}
	cmd.Config(e.Wrapped())

	tags := append(c.tags, "skylab-tool:create-test", "log_location:"+cmd.LogDogAnnotationURL, "luci_project:"+e.LUCIProject)
	if c.qsAccount != "" {
		tags = append(tags, "qs_account:"+c.qsAccount)
	}

	ra := request.Args{
		Cmd:                     cmd,
		SwarmingTags:            tags,
		ProvisionableDimensions: c.getProvisionableDimensions(),
		Dimensions:              c.getDimensions(),
		SchedulableLabels:       c.getLabels(),
		Timeout:                 time.Duration(c.timeoutMins) * time.Minute,
		Priority:                int64(c.priority),
		ParentTaskID:            c.parentTaskID,
	}
	req, err := request.New(ra)

	h, err := newHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Annotate(err, "failed to create http client").Err()
	}
	client, err := swarming.New(ctx, h, e.SwarmingService)
	if err != nil {
		return err
	}

	ctx, cf := context.WithTimeout(ctx, 120*time.Second)
	defer cf()
	resp, err := client.CreateTask(ctx, req)
	if err != nil {
		if err == context.DeadlineExceeded {
			return errors.Reason("timed out while attempting to create swarming task").Err()
		}
		return errors.Annotate(err, "create test").Err()
	}

	fmt.Fprintf(a.GetOut(), "Created Swarming task %s\n", swarming.TaskURL(e.SwarmingService, resp.TaskId))
	return nil
}

func (c *createTestPlanRun) getLabels() inventory.SchedulableLabels {
	labels := inventory.SchedulableLabels{}

	if c.board != "" {
		labels.Board = &c.board
	}
	if c.model != "" {
		labels.Model = &c.model
	}
	if c.pool != "" {
		pool, ok := inventory.SchedulableLabels_DUTPool_value[c.pool]
		if ok {
			labels.CriticalPools = []inventory.SchedulableLabels_DUTPool{inventory.SchedulableLabels_DUTPool(pool)}
		} else {
			labels.SelfServePools = []string{c.pool}
		}
	}
	return labels
}

func (c *createTestPlanRun) getDimensions() []string {
	return c.dimensions
}

func (c *createTestPlanRun) getProvisionableDimensions() []string {
	var provisionableDimensions []string
	if c.image != "" {
		provisionableDimensions = append(provisionableDimensions, "provisionable-cros-version:"+c.image)
	}
	for _, p := range c.provisionLabels {
		provisionableDimensions = append(provisionableDimensions, "provisionable-"+p)
	}
	return provisionableDimensions
}
