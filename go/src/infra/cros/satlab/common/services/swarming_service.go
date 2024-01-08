// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"infra/cros/satlab/common/site"

	"github.com/golang/protobuf/ptypes/timestamp"
	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/scheduler/appengine/task"
	swarmingapi "go.chromium.org/luci/swarming/proto/api_v2"
)

// Task contains the information that we want
// to show on the UI
type Task struct {
	Id      string
	Name    string
	StartAt *timestamp.Timestamp
	// Duration uses second
	Duration  float32
	Url       string
	IsSuccess bool
}

// TasksIterator is a struct contains list of Task
type TasksIterator struct {
	Cursor string

	Tasks []Task
}

// BotEvent contains the information that we want
// to show on the UI
type BotEvent struct {
	Message  string
	Type     string
	Ts       *timestamp.Timestamp
	TaskID   string
	TaskLink string
	Version  string
}

// BotEventsIterator is a struct contains list of events
type BotEventsIterator struct {
	Cursor string

	Events []BotEvent
}

// BotEvent contains the information that we want
// to show on the UI
type Job struct {
	JobId              int32
	Name               string
	CreatedTimeSecUtc  int64
	StartTimeSecUtc    int64
	FinishedTimeSecUtc int64
	Status             pb.Job_JobStatus
	ParentJobId        int32
	Hostname           string
	LabelPool          string
	SatlabId           string
}

// BotEventsIterator is a struct contains list of events
type JobsIterator struct {
	Cursor string

	Jobs []Job
}

// ISwarmingService is the interface provides different services.
type ISwarmingService interface {
	// GetBot get the bot information from swarming API.
	GetBot(ctx context.Context, hostname string) (*swarmingapi.BotInfo, error)

	// ListBotTasks list the bot tasks from swarming API.
	ListBotTasks(ctx context.Context, hostname, cursor string, pageSize int) (*TasksIterator, error)

	// ListBotEvents lsit the bot events from swarming API
	ListBotEvents(ctx context.Context, hostname, cursor string, pageSize int) (*BotEventsIterator, error)

	// ListTasks lsit the tasks from swarming API
	ListTasks(ctx context.Context, tags map[string]string, cursor string, limit int, stateQuery swarmingapi.StateQuery, sortBy swarmingapi.SortQuery) (*JobsIterator, error)
}

// SwarmingService is the implementation of ISwarmingService
type SwarmingService struct {
	client     swarmingapi.BotsClient
	taskClient swarmingapi.TasksClient
}

// NewSwarmingService create a new swarming service
func NewSwarmingService(ctx context.Context) (ISwarmingService, error) {
	options := site.GetAuthOption(ctx)

	a := auth.NewAuthenticator(ctx, auth.SilentLogin, options)
	c, err := a.Client()
	if err != nil {
		return nil, err
	}

	client := swarmingapi.NewBotsClient(&prpc.Client{
		C:       c,
		Options: site.DefaultPRPCOptions,
		Host:    site.SwarmingServiceHost,
	})

	taskClient := swarmingapi.NewTasksClient(&prpc.Client{
		C:       c,
		Options: site.DefaultPRPCOptions,
		Host:    site.SwarmingServiceHost,
	})

	return &SwarmingService{client: client, taskClient: taskClient}, nil
}

// maybePrepend prepend the bot prefix if the hostname doesn't contain
// the prefix
func maybePrepend(hostname string) string {
	prefix := site.GetBotPrefix()
	if strings.HasPrefix(hostname, prefix) {
		return hostname
	}
	return fmt.Sprintf("%s%s", prefix, hostname)
}

// GetBot get the bot information from swarming API.
func (s *SwarmingService) GetBot(
	ctx context.Context,
	hostname string,
) (*swarmingapi.BotInfo, error) {
	return s.client.GetBot(ctx, &swarmingapi.BotRequest{
		BotId: maybePrepend(hostname),
	})
}

func createTaskLink(taskID string) string {
	// If task ID is empty, we can return an empty string
	if taskID == "" {
		return ""
	}
	return fmt.Sprintf("%s%s", site.TaskLinkTemplate, taskID)
}

// ListBotTasks list the bot tasks from swarming API.
func (s *SwarmingService) ListBotTasks(
	ctx context.Context,
	hostname, cursor string,
	pageSize int,
) (*TasksIterator, error) {
	if pageSize == 0 {
		pageSize = 30
	}
	resp, err := s.client.ListBotTasks(ctx, &swarmingapi.BotTasksRequest{
		Limit:  int32(pageSize),
		BotId:  maybePrepend(hostname),
		Cursor: cursor,
		// In the UI, we don't have options to let user to do any filtering.
		// For now, it is fine. Maybe later we can let user to do filtering.
		State: swarmingapi.StateQuery_QUERY_ALL,
		// Same as State, we don't let user to pick any choice now.
		Sort: swarmingapi.SortQuery_QUERY_STARTED_TS,
	})

	if err != nil {
		return nil, err
	}

	tasks := []Task{}

	for _, row := range resp.GetItems() {
		tasks = append(tasks, Task{
			Id:        row.GetRunId(),
			Name:      row.GetName(),
			StartAt:   row.GetStartedTs(),
			Duration:  row.GetDuration(),
			Url:       createTaskLink(row.GetRunId()),
			IsSuccess: !row.GetFailure(),
		})
	}

	return &TasksIterator{
		Cursor: resp.GetCursor(),
		Tasks:  tasks,
	}, nil
}

// ListBotEvents lsit the bot events from swarming API
func (s *SwarmingService) ListBotEvents(
	ctx context.Context,
	hostname, cursor string,
	pageSize int,
) (*BotEventsIterator, error) {
	if pageSize == 0 {
		pageSize = 30
	}

	resp, err := s.client.ListBotEvents(ctx, &swarmingapi.BotEventsRequest{
		Limit:  int32(pageSize),
		BotId:  maybePrepend(hostname),
		Cursor: cursor,
	})

	if err != nil {
		return nil, err
	}

	events := []BotEvent{}

	for _, row := range resp.GetItems() {
		events = append(events, BotEvent{
			Message:  row.GetMessage(),
			Type:     row.GetEventType(),
			Ts:       row.GetTs(),
			TaskID:   row.GetTaskId(),
			TaskLink: createTaskLink(row.GetTaskId()),
			Version:  row.GetVersion(),
		})
	}

	return &BotEventsIterator{Cursor: resp.GetCursor(), Events: events}, nil
}

// ListBotTasks list the bot tasks from swarming API.
func (s *SwarmingService) ListTasks(
	ctx context.Context,
	tags map[string]string,
	cursor string,
	limit int32,
	stateQuery swarmingapi.StateQuery,
	sortBy swarmingapi.SortQuery) (*JobsIterator, error) {

	if limit == 0 {
		limit = 30
	}

	tagsList := []string{}
	if tags != nil {
		for k, v := range tags {
			tagPair := fmt.Sprintf("%s:%s", k, v)
			tagsList = append(tagsList, tagPair)
		}
	} else {
		return nil, errors.New("failed to fetch swarming tasks details due to empty tags.")
	}

	resp, err := s.taskClient.ListTasks(ctx, &swarmingapi.TasksWithPerfRequest{
		Tags:  tagsList,
		Limit: limit,
		State: stateQuery,
		Sort:  sortBy,
	})

	if err != nil {
		return nil, err
	}

	jobs := []Job{}
	for _, row := range resp.GetItems() {
		job, err := getJobDetails(row)
		if err != nil {
			log.Printf("skipping job, due to error: %v", err)
			continue
		}

		jobs = append(jobs, job)
	}

	return &JobsIterator{
		Cursor: resp.GetCursor(),
		Jobs:   jobs,
	}, nil

}

func getJobDetails(taskInfo *swarmingapi.TaskResultResponse) (*Job, error) {
	if taskInfo == nil {
		return nil, errors.New("task is empty, cannot process task details")
	}
	tagsInfo := convertTaskTagsListToMap(taskInfo.GetTags())
	if tagsInfo == nil {
		return nil, errors.New("could not determine task tags")
	}
	job := Job{}
	job.CreatedTimeSecUtc = taskInfo.GetCreatedTs()
	job.StartTimeSecUtc = taskInfo.GetStartedTs()
	job.FinishedTimeSecUtc = taskInfo.CompletedTs()
	job.JobId = int32(tagsInfo["buildbucket_build_id"])
	job.SatlabId = tagsInfo["satlab-id"]
	job.LabelPool = tagsInfo["label-pool"]
	job.ParentJobId = tagsInfo["parent_buildbucket_id"]
	// CTP task we don't need hostname as it is ran on GCE VM bots
	if hostname, ok := task.GetDims()["dut_name"]; ok {
		job.Hostname = hostname
	}
	if tagsInfo["builder"] == "cros_test_platform" {
		if tagsInfo["test-type"] == "testplan" {
			job.Name = tagsInfo["test-plan-id"]
		} else if tagsInfo["test-type"] == "suite" {
			job.Name = tagsInfo["label-suite"]

		}
	} else {
		job.Name = tagsInfo["display_name"]
	}

	// Map the swarming task State to Job status
	switch taskInfo.GetState() {
	case swarmingapi.TaskState_COMPLETED:
		if !taskInfo.GetFailure() {
			job.Status = pb.Job_COMPLETE_SUCCESS
		} else {
			job.Status = pb.Job_COMPLETE_FAILURE
		}
	case swarmingapi.TaskState_RUNNING:
		job.Status = pb.Job_RUNNING
	case swarmingapi.TaskState_PENDING:
		job.Status = pb.Job_PENDING
	case swarmingapi.TaskState_EXPIRED:
		job.Status = pb.Job_EXPIRED
	case swarmingapi.TaskState_TIMED_OUT:
		job.Status = pb.Job_TIMED_OUT
	default:
		job.Status = pb.Job_CANCELED
	}

	return job, nil

}

func convertTaskTagsListToMap(tagsList []string) map[string]string {
	// Create an empty map
	tagsMap := map[string]string{}
	// Iterate over the array and split each key-value pair
	for _, kv := range tagsList {
		parts := strings.Split(kv, ":") // Split using a colon as the separator
		if len(parts) != 2 {
			fmt.Printf("not a value key value pair %v\n", kv)
			continue
		}
		key := parts[0]
		value := parts[1]
		// Add the key-value pair to the map
		tagsMap[key] = value
	}

	return tagsMap
}
