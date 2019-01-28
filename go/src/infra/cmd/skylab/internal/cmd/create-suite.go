// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"encoding/json"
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
	UsageLine: "create-suite {-board BOARD | -model MODEL} -pool POOL -image IMAGE [-suite-id SUITE_ID] [-priority PRIORITY] [-timeout-mins TIMEOUT_MINS] [max-retries MAX_RETRIES] [-tag KEY:VALUE...] [-keyval KEY:VALUE...] SUITE_NAME",
	ShortDesc: "Create a suite task, with the given suite name.",
	LongDesc:  "Create a suite task, with the given suite name.",
	CommandRun: func() subcommands.CommandRun {
		c := &createSuiteRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.StringVar(&c.board, "board", "", "Board to run suite on.")
		c.Flags.StringVar(&c.model, "model", "", "Model to run suite on.")
		c.Flags.StringVar(&c.pool, "pool", "", "Device pool to run suite on.")
		c.Flags.StringVar(&c.image, "image", "", "Fully specified image name to run suite against, e.g. reef-canary/R73-11580.0.0")
		c.Flags.StringVar(&c.suiteID, "suite-id", "", "Specify the suite that the task will wait for to finish. If it's not specified, the task will create a new suite and return immediately.")
		c.Flags.IntVar(&c.priority, "priority", defaultTaskPriority, fmt.Sprint("Specify the priority of the suite. A high value means this suite will be executed in a low priority. It should be an Integer value in ", sortedPriorities()))
		c.Flags.IntVar(&c.timeoutMins, "timeout-mins", 20, "Time (counting from when the task starts) after which task will be killed if it hasn't completed.")
		c.Flags.IntVar(&c.maxRetries, "max-retries", 0, "Maximum retries allowed in total for all child tests of this suite. No retry if it is 0.")
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Swarming tag for suite; may be specified multiple times.")
		c.Flags.Var(flag.StringSlice(&c.keyvals), "keyval", "Autotest keyval for test. Key may not contain : character. May be specified multiple times.")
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
	image       string
	suiteID     string
	priority    int
	timeoutMins int
	maxRetries  int
	tags        []string
	keyvals     []string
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
	suiteName := c.Flags.Arg(0)

	dimensions := []string{"pool:ChromeOSSkylab-suite"}
	keyvals, err := toKeyvalMap(c.keyvals)
	if err != nil {
		return err
	}
	slices, err := getSuiteSlices(c.board, c.model, c.pool, c.image, suiteName, c.suiteID, c.priority, c.timeoutMins, c.maxRetries, dimensions, keyvals)
	if err != nil {
		return errors.Annotate(err, "create suite").Err()
	}

	tags := append(c.tags,
		"skylab-tool:create-suite",
		"luci_project:"+e.LUCIProject,
		"build:"+c.image,
		"suite:"+suiteName)

	s, err := newSwarmingService(ctx, c.authFlags, e)
	if err != nil {
		return errors.Annotate(err, "failed to create Swarming client").Err()
	}

	taskName := c.image + "-" + suiteName
	taskID, err := createSuiteTask(ctx, s, taskName, c.priority, slices, tags)
	if err != nil {
		return errors.Annotate(err, "create suite").Err()
	}
	fmt.Fprintf(a.GetOut(), "Created Swarming task %s\n", swarmingTaskURL(e, taskID))
	return nil
}

func (c *createSuiteRun) validateArgs() error {
	if c.Flags.NArg() == 0 {
		return NewUsageError(c.Flags, "missing suite name")
	}

	if c.board == "" && c.model == "" {
		return NewUsageError(c.Flags, "missing -board or a -model")
	}

	if c.pool == "" {
		return NewUsageError(c.Flags, "missing -pool")
	}

	if c.image == "" {
		return NewUsageError(c.Flags, "missing -image")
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

func newTaskSlice(command []string, dimensions []*swarming.SwarmingRpcsStringPair, timeoutMins int) *swarming.SwarmingRpcsTaskSlice {
	return &swarming.SwarmingRpcsTaskSlice{
		ExpirationSecs:  300,
		WaitForCapacity: false,
		Properties: &swarming.SwarmingRpcsTaskProperties{
			Command:              command,
			Dimensions:           dimensions,
			ExecutionTimeoutSecs: int64(timeoutMins * 60),
		},
	}
}

func getSuiteSlices(board string, model string, pool string, image string, suiteName string, suiteID string, priority int, timeoutMins int, maxRetries int, dimensions []string, keyvals map[string]string) ([]*swarming.SwarmingRpcsTaskSlice, error) {
	dims, err := toPairs(dimensions)
	if err != nil {
		return nil, errors.Annotate(err, "create slices").Err()
	}
	cmd := getRunSuiteCmd(board, model, pool, image, suiteName, suiteID, priority, timeoutMins, maxRetries, keyvals)
	return []*swarming.SwarmingRpcsTaskSlice{newTaskSlice(cmd, dims, timeoutMins)}, nil
}

func getRunSuiteCmd(board string, model string, pool string, image string, suiteName string, suiteID string, priority int, timeoutMins int, maxRetries int, keyvals map[string]string) []string {
	cmd := []string{
		"/usr/local/autotest/bin/run_suite_skylab",
		"--build", image,
		"--board", board,
		"--pool", pool,
		"--suite_name", suiteName,
		"--priority", strconv.Itoa(priority),
		"--timeout_mins", strconv.Itoa(timeoutMins)}
	if model != "" {
		cmd = append(cmd, "--model", model)
	}
	if maxRetries > 0 {
		cmd = append(cmd, "--test_retry")
		cmd = append(cmd, "--max_retries", strconv.Itoa(maxRetries))
	}
	if len(keyvals) > 0 {
		keyvalsJSON, err := json.Marshal(keyvals)
		if err != nil {
			panic(err)
		}
		cmd = append(cmd, "--job_keyvals", string(keyvalsJSON))
	}
	if suiteID == "" {
		cmd = append(cmd, "--create_and_return")
	} else {
		cmd = append(cmd, "--suite_id", suiteID)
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
