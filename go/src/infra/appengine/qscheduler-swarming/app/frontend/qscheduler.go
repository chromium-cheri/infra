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

package frontend

import (
	"context"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"

	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/tutils"
)

type SchedulerPool struct {
	poolID     string
	scheduler  *scheduler.Scheduler
	reconciler *reconciler.State
	config     *qscheduler.SchedulerPoolConfig
}

// QSchedulerServerImpl implements the QSchedulerServer interface.
type QSchedulerServerImpl struct {
	// TODO(akeshet): Implement in-memory cache of SchedulerPool struct, so that
	// we don't need to load and re-persist its state on every call.
	// TODO(akeshet): Implement request batching for AssignTasks and NotifyTasks.
}

// AssignTasks implements QSchedulerServer.
func (s *QSchedulerServerImpl) AssignTasks(ctx context.Context, r *qscheduler.AssignTasksRequest) (*qscheduler.AssignTasksResponse, error) {
	sp := load(ctx, r.PoolId)

	idles := make([]*reconciler.IdleWorker, len(r.Idleworkers))
	for i, v := range r.Idleworkers {
		idles[i] = &reconciler.IdleWorker{
			ID: v.BotId,
			// TODO(akeshet): Compute provisionable labels properly. This should actually
			// be the workers label set minus the scheduler pool's label set.
			ProvisionableLabels: v.Dimensions,
		}
	}

	a := sp.reconciler.AssignTasks(ctx, sp.scheduler, tutils.Timestamp(r.Time), idles...)

	assignments := make([]*qscheduler.TaskAssignment, len(a))
	for i, v := range a {
		assignments[i] = &qscheduler.TaskAssignment{
			BotId:  v.WorkerID,
			TaskId: v.RequestID,
		}
	}
	save(ctx, sp)
	return &qscheduler.AssignTasksResponse{Assignments: assignments}, nil
}

// GetCancellations implements QSchedulerServer.
func (s *QSchedulerServerImpl) GetCancellations(ctx context.Context, r *qscheduler.GetCancellationsRequest) (*qscheduler.GetCancellationsResponse, error) {
	sp := load(ctx, r.PoolId)
	c := sp.reconciler.Cancellations(ctx)
	rc := make([]*qscheduler.GetCancellationsResponse_Cancellation, len(c))
	for i, v := range c {
		rc[i] = &qscheduler.GetCancellationsResponse_Cancellation{BotId: v.WorkerID, TaskId: v.RequestID}
	}
	return &qscheduler.GetCancellationsResponse{Cancellations: rc}, nil
}

// NotifyTasks implements QSchedulerServer.
func (s *QSchedulerServerImpl) NotifyTasks(ctx context.Context, r *qscheduler.NotifyTasksRequest) (*qscheduler.NotifyTasksResponse, error) {
	sp := load(ctx, r.PoolId)
	for _, n := range r.Notifications {
		var t reconciler.TaskUpdate_Type
		if n.State.State == qscheduler.TaskState_QUEUED {
			t = reconciler.TaskUpdate_NEW
		} else if n.State.State == qscheduler.TaskState_RUNNING {
			t = reconciler.TaskUpdate_ASSIGNED
		}
		// TODO(akeshet): Validate that new tasks have dimensions that match the
		// worker pool dimensions for this scheduler pool.
		update := &reconciler.TaskUpdate{
			// TODO(akeshet): implement me. This will be based upon task tags.
			AccountId: "",
			// TODO(akeshet): implement me properly. This should be a separate field
			// of the task state, not the notification time.
			EnqueueTime: n.Time,
			// TODO(akeshet): implement me properly. This should be determined by the
			// difference between the first and last task slice of the task.
			ProvisionableLabels: []string{},
			RequestId:           n.State.TaskId,
			Time:                n.Time,
			Type:                t,
			WorkerId:            n.State.BotId,
		}
		if err := sp.reconciler.Notify(ctx, sp.scheduler, update); err != nil {
			panic(err)
		}
	}
	save(ctx, sp)
	return &qscheduler.NotifyTasksResponse{}, nil
}
