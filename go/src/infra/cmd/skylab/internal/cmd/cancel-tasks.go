// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
	"infra/cmd/skylab_swarming_worker/worker"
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

func printTaskInfo(results []*swarming.SwarmingRpcsTaskResult, siteEnv site.Environment) {
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("Found %d tasks to cancel:\n", len(results))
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
}

func prompt(s string) bool {
	fmt.Fprintf(os.Stderr, s)
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(answer)
	return answer == "y" || answer == "Y"
}

func getSwarmingResultsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	results := make([]*swarming.SwarmingRpcsTaskResult, len(IDs))
	for i, ID := range IDs {
		var r *swarming.SwarmingRpcsTaskResult
		getResult := func() error {
			var err error
			r, err = s.Task.Result(ID).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, getResult); err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("get swarming result for task %s", ID)).Err()
		}
		results[i] = r
	}
	return results, nil
}

func getSwarmingResultsForTags(ctx context.Context, s *swarming.Service, tags []string, includePassed bool) ([]*swarming.SwarmingRpcsTaskResult, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	var results *swarming.SwarmingRpcsTaskList
	getResults := func() error {
		var err error
		results, err = s.Tasks.List().Tags(tags...).Context(ctx).Do()
		return err
	}
	if err := swarmingCallWithRetries(ctx, getResults); err != nil {
		return nil, errors.Annotate(err, fmt.Sprintf("get swarming result for tags %s", tags)).Err()
	}
	var filteredTasks []*swarming.SwarmingRpcsTaskResult
	if !includePassed {
		for _, r := range results.Items {
			// Failure includes: COMPLETED_FAILURE (test failure), TIMED OUT
			// Internal Failure includes: BOT_DIED
			// Tasks in CANCELED, NO_RESOURCE, EXPIRED are skipped (won't be cancel)
			if r.Failure || r.InternalFailure {
				filteredTasks = append(filteredTasks, r)
			}
		}
	} else {
		filteredTasks = results.Items
	}
	return filteredTasks, nil
}

func getSwarmingRequestsForIds(ctx context.Context, IDs []string, s *swarming.Service) ([]*swarming.SwarmingRpcsTaskRequest, error) {
	ctx, cf := context.WithTimeout(ctx, 60*time.Second)
	defer cf()
	requests := make([]*swarming.SwarmingRpcsTaskRequest, len(IDs))
	for i, ID := range IDs {
		var request *swarming.SwarmingRpcsTaskRequest
		getRequest := func() error {
			var err error
			request, err = s.Task.Request(ID).Context(ctx).Do()
			return err
		}
		if err := swarmingCallWithRetries(ctx, getRequest); err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("cancel task %s", ID)).Err()
		}
		requests[i] = request
	}
	return requests, nil
}

func getNewRequests(taskIDs []string, originalRequests []*swarming.SwarmingRpcsTaskRequest, siteEnv site.Environment) (map[string]*swarming.SwarmingRpcsNewTaskRequest, error) {
	newRequests := make(map[string]*swarming.SwarmingRpcsNewTaskRequest)
	cancelTag := fmt.Sprintf("%s:%s", cancelTagKey, cancelTagVal)
	for i, original := range originalRequests {
		originalTags := stringset.NewFromSlice(original.Tags...)
		if originalTags.Has(cancelTag) {
			continue
		}

		newRequest, err := createcancelRequest(original, taskIDs[i], siteEnv)
		if err != nil {
			return nil, errors.Annotate(err, fmt.Sprintf("cancel task %s", original.Name)).Err()
		}
		newRequests[taskIDs[i]] = newRequest
	}
	return newRequests, nil
}

// createcancelRequest modifies a request to produce cancel a Skylab task.
func createcancelRequest(original *swarming.SwarmingRpcsTaskRequest, originalID string, siteEnv site.Environment) (*swarming.SwarmingRpcsNewTaskRequest, error) {
	newURL := worker.GenerateLogDogURL(siteEnv.Wrapped())
	for _, s := range original.TaskSlices {
		cmd := s.Properties.Command
		if cmd[0] != worker.DefaultPath {
			return nil, fmt.Errorf("task was not a Skylab task")
		}

		for j, c := range cmd {
			if c == "-logdog-annotation-url" {
				cmd[j+1] = newURL
			}
		}
	}

	original.Tags = upsertTag(original.Tags, "log_location", newURL)
	original.Tags = upsertTag(original.Tags, cancelTagKey, cancelTagVal)
	original.Tags = upsertTag(original.Tags, "retry_original_task_id", originalID)

	return &swarming.SwarmingRpcsNewTaskRequest{
		Name:       original.Name,
		Tags:       original.Tags,
		TaskSlices: original.TaskSlices,
		Priority:   original.Priority,
	}, nil
}

func upsertTag(tags []string, key string, replacementValue string) []string {
	replacementTag := key + ":" + replacementValue
	for i, t := range tags {
		if strings.HasPrefix(t, key) {
			tags[i] = replacementTag
			return tags
		}
	}
	return append(tags, replacementTag)
}

func printIDMap(w io.Writer, originalTocancelID map[string]string, siteEnv site.Environment) error {
	for originalID, cancelID := range originalTocancelID {
		fmt.Fprintf(w, "cancelning %s\tCreated Swarming task %s\n",
			originalID, swarmingTaskURL(siteEnv, cancelID))
	}

	return nil
}

func printJSONMap(w io.Writer, originalTocancelID map[string]string, siteEnv site.Environment) error {
	outputMap := map[string]map[string]string{
		"original_id_to_cancel_id_map": originalTocancelID,
	}

	outputJSON, err := json.Marshal(outputMap)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, string(outputJSON))

	return nil
}

func dryRun(a subcommands.Application, newRequests map[string]*swarming.SwarmingRpcsNewTaskRequest, siteEnv site.Environment) error {
	for id, r := range newRequests {
		fmt.Fprintf(a.GetOut(), "Would have cancel %s (%s)\n", swarmingTaskURL(siteEnv, id), r.Name)
	}
	return nil
}
