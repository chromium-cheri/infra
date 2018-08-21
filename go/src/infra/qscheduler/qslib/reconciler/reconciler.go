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

// Package reconciler implements logic necessary to reconcile api calls
// (Update, Reap, etc) to qslib with a quotascheduler state.
package reconciler

import (
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/task"
)

// WorkerQueue represents the queue of qscheduler operations that are pending
// for a given worker.
//
// At present, the queue of operations for a worker can be at most 2 elements
// in length, and consists of either:
// - An Abort Job operation followed by an Assign Job operation.
// - An Assign Job operation.
//
// Therefore, instead of representing this as a list of operations, it is
// convenient to flatten this queue into a single object.
//
// TODO: Turn this into a proto, because it will need to get serialized.
type WorkerQueue struct {
	// TODO: Implement me.
}

// Config represents configuration options for a reconciler.
type Config struct {
	// TODO: Implement me.
	// Include things such as:
	// - ACK timeout for worker aborts.
	// - ACK timeout for worker-task assignments.
}

// State represents a quotascheduler state, plus pending operations that are
// in-flight and have not been ACK'ed yet.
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

	// WorkerQueues is a map from worker ids to a queue of pending actions
	// (a WorkerQueue), if there are any pending actions.
	WorkerQueues map[string]*WorkerQueue
}

// ReapingWorker represents a worker that is idle and would like to reap a task.
type ReapingWorker struct {
	// Id is the Id of the idle worker.
	Id string

	// ProvisionableLabels is the set of provisionable labels of the idle worker.
	ProvisionableLabels task.LabelSet
}

// Assignment represents a scheduler-initated operation to assign a task to a worker.
type Assignment struct {
	// WorkerId is the id the worker that is being assigned a task.
	WorkerId string

	// RequestId is the id of the task request that is being assigned.
	RequestId string
}

// ReapFor accepts a slice of idle workers, and returns tasks to be reaped
// for those workers, if any.
func (state *State) ReapFor(workers []ReapingWorker) ([]Assignment , error) {
	// For any workers that already have an assignment in their workerqueue, yield
	// that.
	//
	// Otherwise, consider these workers as Idle, and initiate a new round
	// of the quotascheduler algorithm for them.

	// TODO: Implement me.
	return nil, nil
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
	// TODO: implement me
	return nil, nil
}

// TaskUpdate represents a change in the state of an existing task, or the
// creation of a new task.
type TaskUpdate struct {
	// TODO: Implement me.
	// Should specify things like:
	// - task id
	// - task state (New, Assigned, Cancelled)
	// - worker id (if state is Assigned)
}

// UpdateTasks is called to inform a quotascheduler about task state changes.
//
// Task stateu changes include: creation of new tasks, assignment of task to
// worker, cancellation of a task.
//
// UpdateTasks must be called in order to acknowledge that previously returned
// scheduler operations have been completed (otherwise: subsequent ReapFor or
// GetCancellations will return stale data until internal timeouts within reconciler
// expire).
func (state *State) UpdateTasks(updates []TaskUpdate) error {
	// TODO: Implement me.
	return nil
}
