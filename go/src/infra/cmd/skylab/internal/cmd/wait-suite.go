// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"infra/cmd/skylab/internal/site"
	"io"
	"time"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
)

// WaitSuite subcommand: wait a suite task to finish.
var WaitSuite = &subcommands.Command{
	UsageLine: "wait-suite [FLAGS...] SUITE_TASK_ID",
	ShortDesc: "wait a suite task",
	LongDesc: `Wait a suite task, with the given suite task id.


This command does not wait for the task to start running.`,
	CommandRun: func() subcommands.CommandRun {
		c := &waitSuiteRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.IntVar(&c.timeoutMins, "timeout-mins", 20, "The maxinum minutes to wait for the suite task to finish.")
		return c
	},
}

type waitSuiteRun struct {
	subcommands.CommandRunBase
	authFlags   authcli.Flags
	envFlags    envFlags
	timeoutMins int
}

type taskResult struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Failure bool   `json:"failure"`
}

type waitTaskResult struct {
	Result *taskResult   `json:"result"`
	Stdout string        `json:"stdout"`
	Childs []*taskResult `json:"childs"`
}

func (c *waitSuiteRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *waitSuiteRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	taskID := c.Flags.Arg(0)
	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	tc := make(chan string, 1)
	go func() error {
		repeatedErr := 0
		sleepInterval := time.Duration(1) * time.Minute
		for {
			results, err := getSwarmingResultsForIds(ctx, []string{taskID}, s)
			if err != nil {
				repeatedErr = repeatedErr + 1
				// Service is not responding for at least 3 * 5 minutes.
				if repeatedErr > 3 {
					return err
				}
				time.Sleep(sleepInterval)
				continue
			}
			repeatedErr = 0
			if results[0].State != "RUNNING" {
				break
			}
			time.Sleep(sleepInterval)
		}
		tc <- "Successfully finish waiting for the task."
		return nil
	}()

	select {
	case <-tc:
		results, err := getSwarmingResultsForIds(ctx, []string{taskID}, s)
		if err != nil {
			return err
		}
		stdouts, err := getSwarmingStdoutsForIds(ctx, []string{taskID}, s)
		if err != nil {
			return err
		}
		childs, err := getSwarmingResultsForIds(ctx, results[0].ChildrenTaskIds, s)
		if err != nil {
			return err
		}
		childResults := make([]*taskResult, len(childs))
		for i, c := range childs {
			childResults[i] = &taskResult{Name: c.Name, State: c.State, Failure: c.Failure}
		}
		m := map[string]waitTaskResult{
			taskID: waitTaskResult{
				Result: &taskResult{Name: results[0].Name, State: results[0].State, Failure: results[0].Failure},
				Stdout: stdouts[0].Output,
				Childs: childResults,
			},
		}
		printJSONResults(a.GetOut(), m)
		return nil
	case <-time.After(time.Duration(c.timeoutMins) * time.Minute):
		return fmt.Errorf("timeout in waiting for the suite task to finish")
	}

}

func getSwarmingStdoutsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskOutput, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskOutput, len(IDs))
	for i, ID := range IDs {
		r, err := s.Task.Stdout(ID).Context(ctx).Do()
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("rerun task %s", ID)).Err()
		}
		results[i] = r
	}
	return results, nil
}

func printJSONResults(w io.Writer, m map[string]waitTaskResult) error {
	outputJSON, err := json.Marshal(m)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, string(outputJSON))
	return nil
}
