// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"go.chromium.org/luci/common/data/stringset"

	"github.com/maruel/subcommands"
	"go.chromium.org/luci/auth/client/authcli"
	swarming "go.chromium.org/luci/common/api/swarming/swarming/v1"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/flag"

	"infra/cmd/skylab/internal/site"
)

const showTaskLimit = 5

const rerunTag = "skylab-tool:rerun-tasks"

// RerunTasks subcommand.
var RerunTasks = &subcommands.Command{
	UsageLine: "rerun-tasks [TASK_ID...] [Tags...] [DRY_RUN]",
	ShortDesc: "create copies of tasks to run again",
	LongDesc:  `Create copies of tasks to run again.`,
	CommandRun: func() subcommands.CommandRun {
		c := &rerunTasksRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)

		c.Flags.Var(flag.StringSlice(&c.taskIds), "task-id", "Swarming task ids for locating tests; may be specified multiple times.")
		c.Flags.Var(flag.StringSlice(&c.tags), "tag", "Swarming tags for locating tests; may be specified multiple times.")
		c.Flags.BoolVar(&c.dryRun, "dry-run", false, "Indicating whether it's a dry run.")
		return c
	},
}

type rerunTasksRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  envFlags
	taskIds   []string
	tags      []string
	dryRun    bool
}

func (c *rerunTasksRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		PrintError(a.GetErr(), err)
		return 1
	}
	return 0
}

func (c *rerunTasksRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	if len(c.taskIds) == 0 && len(c.tags) == 0 {
		return NewUsageError(c.Flags, "Need to specify task ID or task tags")
	}

	if len(c.taskIds) > 0 {
		return c.rerunTasksByIds(a, args, env)
	}

	return c.rerunTasksByTags(a, args, env)
}

func (c *rerunTasksRun) rerunTasksByIds(a subcommands.Application, args []string, env subcommands.Env) error {
	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	originalIDs := c.taskIds
	originalTasks, err := getSwarmingResultsForIds(ctx, originalIDs, s)
	if err != nil {
		return err
	}

	answer, err := prompt(originalTasks, siteEnv)
	if err != nil {
		return err
	}
	if answer == "no" {
		return nil
	}

	originalRequests, err := getSwarmingRequestsForIds(ctx, originalIDs, s)
	if err != nil {
		return err
	}

	requests, err := getNewRequests(originalRequests, siteEnv)
	if err != nil {
		return err
	}

	var newRequests []*swarming.SwarmingRpcsNewTaskRequest
	tagSet := stringset.NewFromSlice(c.tags...)
	for _, r := range requests {
		requestTagSet := stringset.NewFromSlice(r.Tags...)
		if !requestTagSet.Contains(tagSet) {
			fmt.Printf("Skip rerunning task as it misses the specified tags: %s\n", r.Name)
			continue
		}
		newRequests = append(newRequests, r)
	}

	if c.dryRun {
		return dryRun(a, newRequests)
	}

	return runTasks(ctx, a, siteEnv, s, newRequests)
}

func (c *rerunTasksRun) rerunTasksByTags(a subcommands.Application, args []string, env subcommands.Env) error {
	siteEnv := c.envFlags.Env()
	ctx := cli.GetContext(a, c, env)
	s, err := newSwarmingService(ctx, c.authFlags, siteEnv)
	if err != nil {
		return err
	}

	originalTasks, err := getSwarmingResultsForTags(ctx, c.tags, s)
	if err != nil {
		return err
	}
	answer, err := prompt(originalTasks, siteEnv)
	if err != nil {
		return err
	}
	if answer == "no" {
		return nil
	}

	originalRequests, err := getSwarmingRequestsForTags(ctx, c.tags, s)
	if err != nil {
		return err
	}

	newRequests, err := getNewRequests(originalRequests, siteEnv)
	if err != nil {
		return err
	}

	if c.dryRun {
		return dryRun(a, newRequests)
	}

	return runTasks(ctx, a, siteEnv, s, newRequests)
}

func prompt(results []*swarming.SwarmingRpcsTaskResult, siteEnv site.Environment) (string, error) {
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Found %d tasks to rerun:\n", len(results))
	for i, r := range results {
		if i < showTaskLimit {
			fmt.Printf("%s\n", swarmingTaskURL(siteEnv, r.TaskId))
		} else {
			break
		}
	}
	if len(results) > showTaskLimit {
		fmt.Printf("... and %d more tasks\n", len(results)-showTaskLimit)
	}
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Do you want to rerun all these %d tasks? [yes/no] > ", len(results))
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	if answer != "yes" && answer != "no" {
		return "", fmt.Errorf("Need to input yes/no")
	}
	return answer, nil
}

func getSwarmingResultsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskResult, len(IDs))
	for i, ID := range IDs {
		r, err := s.Task.Result(ID).Context(ctx).Do()
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("rerun task %s", ID)).Err()
		}
		results[i] = r
	}
	return results, nil
}

func getSwarmingResultsForTags(ctx context.Context, tags []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results, err := s.Tasks.List().Tags(tags...).Context(ctx).Do()
	if err != nil {
		return nil, errors.Annotate(err, fmt.Sprint("Rerun tasks by tags ", tags)).Err()
	}
	return results.Items, nil
}

func getSwarmingRequestsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskRequest, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	requests := make([]*swarming.SwarmingRpcsTaskRequest, len(IDs))
	for i, ID := range IDs {
		request, err := s.Task.Request(ID).Context(ctx).Do()
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("rerun task %s", ID)).Err()
		}
		requests[i] = request
	}
	return requests, nil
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

func getNewRequests(originalRequests []*swarming.SwarmingRpcsTaskRequest, siteEnv site.Environment) ([]*swarming.SwarmingRpcsNewTaskRequest, error) {
	var newRequests []*swarming.SwarmingRpcsNewTaskRequest
	for _, original := range originalRequests {
		originalTagSet := stringset.NewFromSlice(original.Tags...)
		if originalTagSet.Contains(stringset.NewFromSlice([]string{rerunTag}...)) {
			fmt.Printf("Skip rerunning task as it's already a rerun task: %s\n", original.Name)
			continue
		}

		newRequest, err := createRerunRequest(original, siteEnv)
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("rerun task %s", original.Name)).Err()
		}
		newRequests = append(newRequests, newRequest)
	}
	return newRequests, nil
}

// createRerunRequest modifies a request to produce rerun a Skylab task.
func createRerunRequest(original *swarming.SwarmingRpcsTaskRequest, siteEnv site.Environment) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	newURL := generateAnnotationURL(siteEnv)
	for _, s := range original.TaskSlices {
		cmd := s.Properties.Command
		if cmd[0] != "/opt/infra-tools/skylab_swarming_worker" {
			return nil, fmt.Errorf("task was not a Skylab task")
		}

		for j, c := range cmd {
			if c == "-logdog-annotation-url" {
				cmd[j+1] = newURL
			}
		}
	}

	addedRerunTag := false
	for i, t := range original.Tags {
		if strings.HasPrefix(t, "log_location:") {
			original.Tags[i] = "log_location:" + newURL
		}
		if strings.HasPrefix(t, "skylab-tool:") {
			original.Tags[i] = "skylab-tool:rerun-tasks"
			addedRerunTag = true
		}
	}
	if !addedRerunTag {
		original.Tags = append(original.Tags, "skylab-tool:rerun-tasks")
	}

	return newTaskRequest(original.Name, original.Tags, original.TaskSlices, original.Priority), nil
}

func dryRun(a subcommands.Application, newRequests []*swarming.SwarmingRpcsNewTaskRequest) error {
	for _, r := range newRequests {
		fmt.Fprintf(a.GetOut(), "Rerunning %s\n", r.Name)
	}
	return nil
}

func runTasks(ctx context.Context, a subcommands.Application, siteEnv site.Environment, s *swarming.Service, newRequests []*swarming.SwarmingRpcsNewTaskRequest) error {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	for _, r := range newRequests {
		resp, err := s.Tasks.New(r).Context(ctx).Do()
		if err != nil {
			return errors.Annotate(err, fmt.Sprintf("rerun task %s", r.Name)).Err()
		}
		fmt.Fprintf(a.GetOut(), "Rerunning %s\tCreated Swarming task %s\n", r.Name, swarmingTaskURL(siteEnv, resp.TaskId))
	}
	return nil
}
