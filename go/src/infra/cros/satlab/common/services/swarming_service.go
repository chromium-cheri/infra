// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"infra/cros/satlab/common/site"

	"github.com/golang/protobuf/ptypes/timestamp"
	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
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

// Job contains the information that we want
// to show on the UI for a given Job(swarming task)
type Job struct {
	JobId        string
	Name         string
	CreatedTime  *timestamp.Timestamp
	StartTime    *timestamp.Timestamp
	FinishedTime *timestamp.Timestamp
	Status       pb.Job_JobStatus
	ParentJobId  string
	Hostname     string
	LabelPool    string
	SatlabId     string
	TaskUrl      string
	ResultsURL   string
}

// JobsIterator is a struct contains list of events
type JobsIterator struct {
	Cursor string
	Jobs   []*pb.Job
}

// ISwarmingService is the interface provides different services.
type ISwarmingService interface {
	// GetBot get the bot information from swarming API.
	GetBot(ctx context.Context, hostname string) (*swarmingapi.BotInfo, error)

	// ListBotTasks list the bot tasks from swarming API.
	ListBotTasks(ctx context.Context, hostname, cursor string, pageSize int) (*TasksIterator, error)

	// ListBotEvents lsit the bot events from swarming API
	ListBotEvents(ctx context.Context, hostname, cursor string, pageSize int) (*BotEventsIterator, error)

	// ListTasks lists the tasks from swarming API based on the tags passed.
	// ListTasks(ctx context.Context, tags []*pb.Tag,	startTime *timestamp.Timestamp,	endTime *timestamp.Timestamp, pageToken string, limit int32, stateQuery pb.StateQuery, sortBy pb.SortBy) (*JobsIterator, error)
	ListTasks(ctx context.Context, in *pb.ListJobsRequest) (*JobsIterator, error)
}

// SwarmingService is the implementation of ISwarmingService
type SwarmingService struct {
	// Swarming Bot Client
	client swarmingapi.BotsClient
	// Swarming Tasks Client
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

func (s *SwarmingService) ListTasks(ctx context.Context, in *pb.ListJobsRequest) (*JobsIterator, error) {
	logging.Infof(ctx, "ListTasks: Limit %s", in.GetLimit())

	// Max of 1000 tasks can be fetched by swarming ListTasks
	maxLimit := in.GetLimit()
	if maxLimit == 0 || maxLimit > 1000 {
		maxLimit = 30
	}

	tags := []string{}
	//  Swarming ListTasks RPC uses concatenated key:value pair as list of string for tags. eg: ["drone:xyz", "pool:abc"]
	if in.GetTags() != nil {
		for _, v := range in.GetTags() {
			tagPair := fmt.Sprintf("%s:%v", v.GetKey(), v.GetValue())
			tags = append(tags, tagPair)
		}
	} else {
		logging.Errorf(ctx, "failed to list tasks with empty tags.")
		return nil, errors.New("failed to list tasks with empty tags.")
	}
	// Fine tune filters to get only CTP builds when search is for suite or testplan
	if in.JobType == pb.Job_SUITE || in.JobType == pb.Job_TESTPLAN {
		tags = append(tags, fmt.Sprintf("%s:%s", site.BuilderTag, site.GetCTPBuilder()))
	}

	logging.Infof(ctx, "ListTasks Tag Filters: %v", tags)

	logging.Infof(ctx, "Sending Request")
	logging.Infof(ctx, "swarmingapi.StateQuery(stateQuery): %v", swarmingapi.StateQuery(in.GetQueryStatus()))
	logging.Infof(ctx, "swarmingapi.SortQuery(sortBy): %v", swarmingapi.SortQuery(in.GetSortBy()))

	// Swarming API to list all tasks for given filters.
	resp, err := s.taskClient.ListTasks(ctx, &swarmingapi.TasksWithPerfRequest{
		Start:  in.GetCreatedTimeGt(),
		End:    in.GetCreatedTimeLt(),
		Tags:   tags,
		Limit:  int32(maxLimit),
		State:  swarmingapi.StateQuery(in.GetQueryStatus()),
		Sort:   swarmingapi.SortQuery(in.GetSortBy()),
		Cursor: in.GetPageToken(),
	})

	if err != nil {
		logging.Errorf(ctx, "failed to list tasks with tags %s, error: %v", strings.Join(tags, " "), err)
		return nil, err
	}

	jobs := []*pb.Job{}
	// Iterate through the list of tasks fetched from Swarming
	for _, row := range resp.GetItems() {
		// Extract the required information for UI from the Swarming task
		job, err := getJobDetails(ctx, row)
		logging.Infof(ctx, "JOB Details : %v /n", job)
		if err != nil {
			logging.Infof(ctx, "skipping job, due to error: %v", err)
			continue
		}
		jobs = append(jobs, job)
	}

	return &JobsIterator{
		Cursor: resp.GetCursor(),
		Jobs:   jobs,
	}, nil

}

// getJobDetails extracts tasks details required for Satlab UI
func getJobDetails(ctx context.Context, taskInfo *swarmingapi.TaskResultResponse) (*pb.Job, error) {

	if taskInfo == nil {
		logging.Infof(ctx, "taskInfo nil, cannot process task details")
		return nil, errors.New("task is empty, cannot process task details")
	}

	logging.Infof(ctx, "Before Converted Tags %v", taskInfo.GetTags())

	tagsInfo := convertTagsSliceToMap(taskInfo.GetTags())
	logging.Infof(ctx, "Converted Tags %v", tagsInfo)

	if tagsInfo == nil {
		logging.Infof(ctx, "could not determine task tags")
		return nil, errors.New("could not determine task tags")
	}

	job := pb.Job{}
	job.CreatedTime = taskInfo.GetCreatedTs()
	job.StartTime = taskInfo.GetStartedTs()
	job.FinishedTime = taskInfo.GetCompletedTs()
	job.Status = getJobStatus(taskInfo)

	job.JobId = tagsInfo[site.BuildBucketIdTag]
	job.SatlabId = tagsInfo[site.SatlabIdTag]
	job.LabelPool = tagsInfo[site.LabelPoolTag]
	job.ParentJobId = tagsInfo[site.ParentBuildBucketIdTag]

	if tagsInfo[site.BuilderTag] == site.GetCTPBuilder() {
		if tagsInfo[site.TestTypeTag] == site.TestPlan {
			job.Name = tagsInfo[site.TestPlanIdTag]
		} else if tagsInfo[site.TestTypeTag] == site.Suite {
			job.Name = tagsInfo[site.LabelSuiteTag]

		}
	} else {
		job.Name = tagsInfo[site.DisplayNameTag]
		// CTP task we don't need hostname as it is ran on GCE VM bots
		job.Hostname = getDutHostName(taskInfo.GetBotDimensions())
	}

	logging.Infof(ctx, "Job with details %s, %s, %s", job.LabelPool, job.Name, job.Hostname)
	return &job, nil
}

// getJobStatus converts Swarming Task state to Satlab Job status
func getJobStatus(taskInfo *swarmingapi.TaskResultResponse) pb.Job_JobStatus {
	// Map the swarming task State to Job status
	switch taskInfo.GetState() {
	case swarmingapi.TaskState_COMPLETED:
		if !taskInfo.GetFailure() {
			return pb.Job_COMPLETE_SUCCESS
		} else {
			return pb.Job_COMPLETE_FAILURE
		}
	case swarmingapi.TaskState_RUNNING:
		return pb.Job_RUNNING
	case swarmingapi.TaskState_PENDING:
		return pb.Job_PENDING
	case swarmingapi.TaskState_EXPIRED:
		return pb.Job_EXPIRED
	case swarmingapi.TaskState_TIMED_OUT:
		return pb.Job_TIMED_OUT
	default:
		return pb.Job_ABORTED
	}
}

// getDutHostName gets the DUT hostname from swarming task's bot dimensions.
func getDutHostName(botDims []*swarmingapi.StringListPair) string {
	for _, dim := range botDims {
		if dim.Key != site.DutNameTag {
			continue
		}
		if len(dim.Value) != 1 {
			return ""
		}
		return dim.Value[0]
	}
	return ""
}

// convertTagsSliceToMap converts the list of key:value strings to map
func convertTagsSliceToMap(tags []string) map[string]string {
	// Create an empty map
	tagsMap := map[string]string{}
	// Iterate over the array and split each key-value pair
	for _, kv := range tags {
		parts := strings.SplitAfterN(kv, ":", 2) // Split using a colon as the separator
		if len(parts) != 2 {
			continue
		}
		key := parts[0]
		value := parts[1]
		// Add the key-value pair to the map
		tagsMap[key] = value
	}

	return tagsMap
}
