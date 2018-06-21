// Copyright 2018 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package app

import (
	"net/url"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/sync/parallel"
	"golang.org/x/net/context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
)

const (
	// This swarming tag associates the task with a luci project,
	// allowing the milo UI to work with the swarming UI.
	luciProjectTag = "luci_project:chromiumos"

	luciferToolsDeploymentPath = "/opt/infra-tools/usr/bin"
	skylabSwarmingWorkerPath   = luciferToolsDeploymentPath + "/skylab_swarming_worker"
)

// taskerServerImpl implements the fleet.TaskerServer interface.
type taskerServerImpl struct {
	swarmingClientFactory
}

func (*taskerServerImpl) TriggerRepairOnIdle(context.Context, *fleet.TriggerRepairOnIdleRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfyRawErrors(err)
	}()

	return nil, status.Errorf(codes.Unimplemented, "Not Implemented")
}

func (*taskerServerImpl) TriggerRepairOnRepairFailed(context.Context, *fleet.TriggerRepairOnRepairFailedRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfyRawErrors(err)
	}()

	return nil, status.Errorf(codes.Unimplemented, "Not Implemented")
}

func (tsi *taskerServerImpl) EnsureBackgroundTasks(c context.Context, req *fleet.EnsureBackgroundTasksRequest) (resp *fleet.TaskerTasksResponse, err error) {
	defer func() {
		err = grpcfyRawErrors(err)
	}()

	bses, err := getBotSummariesFromDatastore(c, req.Selectors)
	if err != nil {
		return nil, errors.Annotate(err, "failed to obtain requested bots from datastore").Err()
	}

	sc, err := tsi.swarmingClient(c, swarmingInstance)
	if err != nil {
		return nil, errors.Annotate(err, "failed to obtain Swarming client").Err()
	}

	// Closed by the master goroutine when all tasks have been enqueued.
	botTasksC := make(chan *fleet.TaskerBotTasks, 1)
	errC := make(chan error, 1)
	defer close(errC)
	go func() {
		//This goroutine is referred to as the "master goroutine".
		defer close(botTasksC)

		errC <- parallel.WorkPool(maxConcurrentSwarmingCalls, func(workC chan<- func() error) {
			for i := range bses {
				// In-scope variable for goroutine closure.
				bse := bses[i]
				f := func() error {
					return ensureBackgroundTasksForBot(c, sc, req, bse.DutID, botTasksC)
				}
				select {
				case <-c.Done():
					return
				case workC <- f:
					continue
				}
			}
		})
	}()

	// TODO(pprabhu) Figure out a way to pre-allocate array here.
	botTasks := []*fleet.TaskerBotTasks{}
	for bt := range botTasksC {
		botTasks = append(botTasks, bt)
	}
	resp = &fleet.TaskerTasksResponse{
		BotTasks: botTasks,
	}
	select {
	case err := <-errC:
		return resp, err
	default:
		// WorkPool may terminate silently due to c.Done().
		return resp, c.Err()
	}
}

var dutStateForTask = map[fleet.TaskType]string{
	fleet.TaskType_Reset:   "needs_reset",
	fleet.TaskType_Cleanup: "needs_cleanup",
	fleet.TaskType_Repair:  "needs_repair",
}

func ensureBackgroundTasksForBot(c context.Context, sc SwarmingClient, req *fleet.EnsureBackgroundTasksRequest, dutID string, botTasksC chan *fleet.TaskerBotTasks) error {
	ts := make([]*fleet.TaskerTask, 0, req.TaskCount)
	for i := int32(0); i < req.TaskCount; i++ {
		tid, err := sc.CreateTask(c, &SwarmingCreateTaskArgs{
			Pool:                 swarmingBotPool,
			DutID:                dutID,
			DutState:             dutStateForTask[req.Type],
			Cmd:                  luciferAdminTaskCmd(req.Type),
			Priority:             req.Priority,
			ExecutionTimeoutSecs: backgroundTaskExecutionTimeoutSecs,
			ExpirationSecs:       backgroundTaskExpirationSecs,
			Tags:                 []string{luciProjectTag},
		})
		if err != nil {
			return errors.Annotate(err, "Error when creating %dth task for dut %s", i+1, dutID).Err()
		}
		ts = append(ts, &fleet.TaskerTask{
			Type:    req.Type,
			TaskUrl: swarmingUrlForTask(tid),
		})
	}
	bt := &fleet.TaskerBotTasks{
		DutId: dutID,
		Tasks: ts,
	}
	select {
	case <-c.Done():
		// Context error will be returned only once, outside of the WorkPool.
		return nil
	case botTasksC <- bt:
	}
	return nil
}

func luciferAdminTaskCmd(ttype fleet.TaskType) []string {
	return []string{
		skylabSwarmingWorkerPath,
		"-task-name", strings.ToLower(ttype.String()),
	}
}

func swarmingUrlForTask(tid string) string {
	u := url.URL{
		Scheme: "https",
		Host:   swarmingInstance,
		Path:   "task",
	}
	q := u.Query()
	q.Set("id", tid)
	u.RawQuery = q.Encode()
	return u.String()
}
