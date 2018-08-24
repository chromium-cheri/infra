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

// Package reconciler implements logic necessary to reconcile the state of
// a worker and task pool (such as swarming) with the state of a quotascheduler
// pool, as implemented by the scheduler package of this project.
//
// reconciler provides a State struct with the following principle methods:
//
//  - ReapFor(workers): Informs the quotascheduler that the given workers
//    are idle and determines new tasks for them to be assigned.
//  - GetCancellations(): Determine which workers should have their currently
//    running tasks aborted.
//  - Notify(task updates): Informs the quotascheduler of task state changes,
//    to enqueue new tasks or acknowledge that scheduler assignments (from
//    ReapFor and GetCancellations) have been completed.
//
// Not yet implemented methods:
//  - UpdateConfig(config): Informs quotascheduler of a new configuration,
//    (for instance, containing new account policies).
package reconciler

import (
	"fmt"
	"time"

	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/task"
)

// Config represents configuration options for a reconciler.
type Config struct {
	// TODO: Implement me.
	// Include things such as:
	// - ACK timeout for worker aborts.
	// - ACK timeout for worker-task assignments.
}

// State represents the state of a reconciler, which includes:
// - The quotascheduler state.
// - The quotascheduler configuration.
// - Pending assignments for workers that have been decided upon by the
//   quotascheduler but not yet acknowledged as completed.
//
// TODO: Turn this into a proto, because it will need to get serialized.
type State struct {
	// QsState is the quotascheduler state.
	//
	// TODO: factor this into a qslib.Scheduler struct that hides state details,
	// and just exposes some API methods.
	QsState *types.State

	// QsConfig is the quotascheduler configuration.
	QsConfig *types.Config

	// Config is the reconciler configuration.
	Config *Config

	// WorkerAssignments is a map from worker ids to the pending
	// (not yet acknowledged) assignment for that worker, if any.
	WorkerAssignments map[string]*types.Assignment
}

// New creates a new reconciler state.
func New(t time.Time) *State {
	s := &State{
		types.NewState(),
		types.NewConfig(),
		&Config{},
		make(map[string]*types.Assignment),
	}
	s.QsState.LastAccountUpdate = tutils.TimestampProto(t)
	return s
}

// ReapingWorkers describes a set of workers that are reaping new tasks.
//
// It is a map from worker id to the Provisionable Label set of the worker.
type ReapingWorkers map[string]task.LabelSet

// Assignments describes a set of request ids to be assigned to workers.
//
// It is a map from worker id to request id.
type Assignments map[string]string

// ReapFor accepts a slice of idle workers, and returns tasks to be reaped
// for those workers, if any.
func (state *State) ReapFor(workers ReapingWorkers, t time.Time) (Assignments, error) {
	idleWorkers := make(ReapingWorkers)
	ans := make(Assignments)

	// For any workers that already have an assignment in their workerqueue, yield
	// that.
	for id, labels := range workers {
		if a, ok := state.WorkerAssignments[id]; ok {
			ans[id] = a.RequestId
		} else {
			idleWorkers[id] = labels
		}
	}

	if err := scheduler.UpdateAccounts(state.QsState, state.QsConfig, t); err != nil {
		return nil, err
	}

	// Mark newly idle workers as idle, with appropriate provisionable labels.
	for id, labels := range idleWorkers {
		state.QsState.Workers[id] = types.NewWorker(labels...)
	}

	assignments := scheduler.QuotaSchedule(state.QsState, state.QsConfig, t)

	for _, a := range assignments {
		state.WorkerAssignments[a.WorkerId] = a

		if _, ok := workers[a.WorkerId]; ok {
			ans[a.WorkerId] = a.RequestId
		}
	}

	return ans, nil
}

// Cancellation represents a scheduler-initated operation to cancel a task on a worker.
// The worker should be aborted if and only if it is currently running the given task.
type Cancellation struct {
	// WorkerId is the id the worker where we should cancel a task.
	WorkerId string

	// RequestId is the id of the task that we should request.
	RequestId string
}

// GetCancellations returns the set of workers and tasks that should be cancelled.
func (state *State) GetCancellations() ([]Cancellation, error) {
	var cancellations []Cancellation
	for _, a := range state.WorkerAssignments {
		if a.Type == types.Assignment_PREEMPT_WORKER {
			cancellations = append(cancellations, Cancellation{a.WorkerId, a.AbortedRequestId})
		}
	}
	return cancellations, nil
}

// Notify is called to inform a quotascheduler about task state changes.
//
// Task state changes include: creation of new tasks, assignment of task to
// worker, cancellation of a task.
//
// UpdateTasks must be called in order to acknowledge that previously returned
// scheduler operations have been completed (otherwise: subsequent ReapFor or
// GetCancellations will return stale data until internal timeouts within reconciler
// expire).
func (state *State) Notify(updates ...*TaskUpdate) error {
	// TODO: Determine whether updates should be time-order sorted, and if so
	// whether to do that sorting here or to require if from the caller.

	for _, u := range updates {
		switch u.Type {
		case TaskUpdate_NEW:
			// TODO: Handle new tasks that are already running on a worker.
			state.QsState.Requests[u.RequestId] = &task.Request{
				AccountId: u.AccountId,
				// TODO: u.Time corresponds to the pubsub message time
				// rather than the task enqueue time. Consider adding a new
				// field to TaskUpdate for specifying EnqueueTime separately.
				EnqueueTime: u.Time,
				Labels:      u.ProvisionableLabels,
			}

		case TaskUpdate_ASSIGNED:
			// TODO: Gracefully handle a task being assigned to an unexpected worker.
			a := state.WorkerAssignments[u.WorkerId]
			if a.WorkerId != u.WorkerId {
				// This should never happen, it indicates a mismatch between
				// the keys of WorkerAssignments and the values.
				panic(fmt.Sprintf("Expected worker id %s, got %s", u.WorkerId, a.WorkerId))
			}
			if a.RequestId != u.RequestId {
				panic(fmt.Sprintf("Unexpected assignment of task %s to worker %s, expected task %s.", u.RequestId, u.WorkerId, a.RequestId))
			}
			delete(state.WorkerAssignments, u.WorkerId)

		case TaskUpdate_INTERRUPTED:
			// TODO: Gracefully handle unexpected interruption updates.
			a := state.WorkerAssignments[u.WorkerId]
			if a.WorkerId != u.WorkerId {
				// This should never happen, it indicates a mismatch between
				// the keys of WorkerAssignments and the values.
				panic(fmt.Sprintf("Expected worker id %s, got %s", u.WorkerId, a.WorkerId))
			}
			if a.Type != types.Assignment_PREEMPT_WORKER {
				panic(fmt.Sprintf("Unexpected interruption of task %s on worker %s", u.RequestId, u.WorkerId))
			}
			if a.RequestId != u.RequestId {
				panic(fmt.Sprintf("Got interruption of task %s on worker %s, expected task %s", u.RequestId, u.WorkerId, a.RequestId))
			}
			// The expected interruption occurred, so remove it from queue and
			// replace it by an idle-assignment for the worker.
			state.WorkerAssignments[a.WorkerId] = &types.Assignment{
				Priority:  a.Priority,
				RequestId: a.RequestId,
				Time:      u.Time,
				Type:      types.Assignment_IDLE_WORKER,
				WorkerId:  a.WorkerId,
			}
		}
	}

	return nil
}
