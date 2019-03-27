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
	UsageLine: "wait-suite [FLAGS...] SUITE_SWARMING_TASK_ID",
	ShortDesc: "wait for a suite task to complete",
	LongDesc:  `Wait for the suite with the given swarming task id to complete, and summarize its results.`,
	CommandRun: func() subcommands.CommandRun {
		c := &waitSuiteRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.IntVar(&c.timeoutMins, "timeout-mins", 20, "The maxinum number of minutes to wait for the suite task to finish.")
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
	SuiteResult  *taskResult   `json:"suite-result"`
	Stdout       string        `json:"stdout"`
	ChildResults []*taskResult `json:"child-results"`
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
	if taskID == "" {
		return NewUsageError(c.Flags, "missing swarming task ID")
	}

	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	suiteErr := make(chan error, 1)
	// Repeatedly attempt to check whether the suite task is finished.
	// Returning after either a success or a maximum attempt count of errors happen or a timeout is reached.
	go func(cancelCtx context.Context) {
		defer close(suiteErr)
		repeatedErr := 0
		sleepInterval := time.Duration(5 * time.Minute)
		for {
			results, err := getSwarmingResultsForIds(cancelCtx, []string{taskID}, s)
			if err != nil {
				if cancelCtx.Err() != nil {
					suiteErr <- err
					return
				}
				fmt.Fprintln(a.GetErr(), err)
				repeatedErr++
				// Service is not responding for at least 3 * 5 minutes.
				if repeatedErr >= 3 {
					suiteErr <- err
					return
				}
				if err = sleepOrCancel(cancelCtx, sleepInterval); err != nil {
					suiteErr <- err
					return
				}
				continue
			}
			repeatedErr = 0
			// Possible values:
			//   "BOT_DIED"
			//   "CANCELED"
			//   "COMPLETED"
			//   "EXPIRED"
			//   "INVALID"
			//   "KILLED"
			//   "NO_RESOURCE"
			//   "PENDING"
			//   "RUNNING"
			//   "TIMED_OUT"
			// Only retry when State=RUNNING or PENDING
			if results[0].State != "RUNNING" && results[0].State != "PENDING" {
				return
			}
			if err = sleepOrCancel(cancelCtx, sleepInterval); err != nil {
				suiteErr <- err
				return
			}
		}
	}(cancelCtx)

	select {
	case err := <-suiteErr:
		if err != nil {
			return err
		}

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
				SuiteResult:  &taskResult{Name: results[0].Name, State: results[0].State, Failure: results[0].Failure},
				Stdout:       stdouts[0].Output,
				ChildResults: childResults,
			},
		}
		printJSONResults(a.GetOut(), m)
		return nil
	case <-time.After(time.Duration(c.timeoutMins) * time.Minute):
		cancel()
		return fmt.Errorf("timed out waiting for the suite task to finish")
	}
}

func sleepOrCancel(ctx context.Context, duration time.Duration) error {
	sleepTimer := time.NewTimer(duration)
	select {
	case <-sleepTimer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func getSwarmingStdoutsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskOutput, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskOutput, len(IDs))
	for i, ID := range IDs {
		r, err := s.Task.Stdout(ID).Context(ctx).Do()
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("get swarming stdout for task %s", ID)).Err()
		}
		results[i] = r
	}
	return results, nil
}

func printJSONResults(w io.Writer, m map[string]waitTaskResult) {
	outputJSON, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	fmt.Fprintf(w, string(outputJSON))
}
