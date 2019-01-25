// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"fmt"
	"strconv"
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

// CreateSuite subcommand: create a suite task.
var CreateSuite = &subcommands.Command{
	UsageLine: "create-suite {-board BOARD | -model MODEL} -pool POOL -suite-name SUITE_NAME -build BUILD [-cheets-build CHEETS_BUILD] [-priority PRIORITY] [-tag KEY:VALUE...]",
	ShortDesc: "Create a suite task, with the given suite name.",
	LongDesc:  "Create a suite task, with the given suite name.",
	CommandRun: func() subcommands.CommandRun {
		c := &createSuiteRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.board, "board", "", "Board to run suite on.")
		c.Flags.StringVar(&c.model, "model", "", "Model to run suite on.")
		c.Flags.StringVar(&c.pool, "pool", "", "Device pool to run suite on.")
		c.Flags.StringVar(&c.suiteName, "suite-name", "", "The suite to run.")
		c.Flags.StringVar(&c.build, "build", "", "Specify the build to run the suite with, e.g. reef-release/R73-11635.0.0.")
		c.Flags.StringVar(&c.cheetsBuild, "cheets-build", "", "Specify the Android build to run the suite with, e.g. git_pi-arc/cheets_x86_64-userdebug/5252207.")
		c.Flags.IntVar(&c.priority, "priority", defaultTaskPriority, fmt.Sprint("Specify the priority of the suite. A high value means this suite will be executed in a low priority. It should be an Integer value in ", sortedPriorities()))
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Swarming tag for test; may be specified multiple times.")
		return c
	},
}

type createSuiteRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    envFlags
	board       string
	model       string
	pool        string
	suiteName   string
	build       string
	cheetsBuild string
	priority    int
	tags        []string
}

func (c *createSuiteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *createSuiteRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if err := c.validateArgs(); err != nil {
		return err
	}

	ctx := cli.GetContext(a, c, env)
	e := c.envFlags.Env()

	dimensions := []string{"pool:ChromeOSSkylab-suite"}
	slices, err := getSuiteSlices(c.board, c.model, c.pool, c.build, c.cheetsBuild, c.suiteName, c.priority, dimensions)
	if err != nil {
		return errors.Annotate(err, "create suite").Err()
	}

	tags := []string{
		"skylab-tool:create-suite",
		"luci_project:" + e.LUCIProject,
		"build:" + c.build,
		"suite:" + c.suiteName}
	if c.cheetsBuild != "" {
		tags = append(tags, "cheets-build:"+c.cheetsBuild)
	}

	s, err := newSwarmingService(ctx, c.authFlags, e)
	if err != nil {
		return errors.Annotate(err, "failed to create Swarming client").Err()
	}

	taskName := c.build + "-" + c.suiteName
	taskID, err := createSuiteTask(ctx, s, taskName, c.priority, slices, tags)
	if err != nil {
		return errors.Annotate(err, "create suite").Err()
	}
	fmt.Fprintf(a.GetOut(), "Created Swarming task %s\n", swarmingTaskURL(e, taskID))
	return nil
}

func (c *createSuiteRun) validateArgs() error {
	if c.board == "" && c.model == "" {
		return NewUsageError(c.Flags, "missing -board or a -model")
	}

	if c.pool == "" {
		return NewUsageError(c.Flags, "missing -pool")
	}

	if c.build == "" {
		return NewUsageError(c.Flags, "missing -build")
	}

	if c.suiteName == "" {
		return NewUsageError(c.Flags, "missing -suite-name")
	}

	if !valueInMap(c.priority, taskPriorityMap) {
		return NewUsageError(c.Flags, fmt.Sprintf("Invalid priority %d. Priority should be an Integer in %v", c.priority, sortedPriorities()))
	}

	return nil
}

func valueInMap(v int, m map[string]int) bool {
	for _, value := range m {
		if v == value {
			return true
		}
	}
	return false
}

func arrayToString(a []int, delim string) string {
	return strings.Trim(strings.Replace(fmt.Sprint(a), " ", delim, -1), "[]")
}

func newTaskSlice(command []string, dimensions []*swarming.SwarmingRpcsStringPair) *swarming.SwarmingRpcsTaskSlice {
	return &swarming.SwarmingRpcsTaskSlice{
		ExpirationSecs:  300,
		WaitForCapacity: false,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Command:              command,
			Dimensions:           dimensions,
			ExecutionTimeoutSecs: 60 * 60,
		},
	}
}

func getSuiteSlices(board string, model string, pool string, build string, cheetsBuild string, suiteName string, priority int, dimensions []string) ([]*swarming.SwarmingRpcsTaskSlice, error) {
	dims, err := toPairs(dimensions)
	if err != nil {
		return nil, errors.Annotate(err, "create slices").Err()
	}
	cmd := getRunSuiteCmd(board, model, pool, build, cheetsBuild, suiteName, priority)
	return []*swarming.SwarmingRpcsTaskSlice{newTaskSlice(cmd, dims)}, nil
}

func getRunSuiteCmd(board string, model string, pool string, build string, cheetsBuild string, suiteName string, priority int) []string {
	cmd := []string{
		"/usr/local/autotest/bin/run_suite_skylab",
		"--build", build,
		"--board", board,
		"--pool", pool,
		"--suite_name", suiteName,
		"--priority", strconv.Itoa(priority),
		// By default the script creates the suite and return immediately, to avoid task timeout.
		"--create_and_return"}
	if model != "" {
		cmd = append(cmd, "--model", model)
	}
	if cheetsBuild != "" {
		cmd = append(cmd, "--cheets_build", cheetsBuild)
	}
	return cmd
}

func createSuiteTask(ctx context.Context, s *swarming.Service, taskName string, priority int, slices []*swarming.SwarmingRpcsTaskSlice, tags []string) (taskID string, err error) {
	req := newTaskRequest(taskName, tags, slices, int64(priority))
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	resp, err := s.Tasks.New(req).Context(ctx).Do()
	if err != nil {
		return "", errors.Annotate(err, "create suite").Err()
	}

	return resp.TaskId, nil
}
