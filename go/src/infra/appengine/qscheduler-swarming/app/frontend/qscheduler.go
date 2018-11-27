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
	"sort"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"
	"infra/swarming"

	"github.com/pkg/errors"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/data/stringset"
	"go.chromium.org/luci/common/logging"

	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/tutils"
)

type QSchedulerState struct {
	schedulerID string
	scheduler   *scheduler.Scheduler
	reconciler  *reconciler.State
	config      *qscheduler.SchedulerPoolConfig
}

// QSchedulerServerImpl implements the QSchedulerServer interface.
type QSchedulerServerImpl struct {
	// TODO(akeshet): Implement in-memory cache of SchedulerPool struct, so that
	// we don't need to load and re-persist its state on every call.
	// TODO(akeshet): Implement request batching for AssignTasks and NotifyTasks.
	// TODO(akeshet): Determine if go.chromium.org/luci/server/caching has a
	// solution for in-memory caching like this.
}

// AssignTasks implements QSchedulerServer.
func (s *QSchedulerServerImpl) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	var response *swarming.AssignTasksResponse

	doAssign := func(ctx context.Context) error {
		sp, err := load(ctx, r.SchedulerId)
		if err != nil {
			return err
		}

		idles := make([]*reconciler.IdleWorker, len(r.IdleBots))
		for i, v := range r.IdleBots {
			if !isSubsetOf(sp.config.Labels, v.Dimensions) {
				return errors.Errorf("Bot does not contain all required dimensions for this scheduler.")
			}
			idles[i] = &reconciler.IdleWorker{
				ID: v.BotId,
				ProvisionableLabels: differenceOf(v.Dimensions, sp.config.Labels),
			}
		}

		a, err := sp.reconciler.AssignTasks(ctx, sp.scheduler, tutils.Timestamp(r.Time), idles...)
		if err != nil {
			return nil
		}

		assignments := make([]*swarming.TaskAssignment, len(a))
		for i, v := range a {
			assignments[i] = &swarming.TaskAssignment{
				BotId:  v.WorkerID,
				TaskId: v.RequestID,
			}
		}
		if err := save(ctx, sp); err != nil {
			return err
		}
		response = &swarming.AssignTasksResponse{Assignments: assignments}
		return nil
	}

	if err := datastore.RunInTransaction(ctx, doAssign, nil); err != nil {
		return nil, err
	}

	return response, nil
}

// GetCancellations implements QSchedulerServer.
func (s *QSchedulerServerImpl) GetCancellations(ctx context.Context, r *swarming.GetCancellationsRequest) (*swarming.GetCancellationsResponse, error) {
	sp, err := load(ctx, r.SchedulerId)
	if err != nil {
		return nil, err
	}

	c := sp.reconciler.Cancellations(ctx)
	rc := make([]*swarming.GetCancellationsResponse_Cancellation, len(c))
	for i, v := range c {
		rc[i] = &swarming.GetCancellationsResponse_Cancellation{BotId: v.WorkerID, TaskId: v.RequestID}
	}
	return &swarming.GetCancellationsResponse{Cancellations: rc}, nil
}

// NotifyTasks implements QSchedulerServer.
func (s *QSchedulerServerImpl) NotifyTasks(ctx context.Context, r *swarming.NotifyTasksRequest) (*swarming.NotifyTasksResponse, error) {

	doNotify := func(ctx context.Context) error {
		sp, err := load(ctx, r.SchedulerId)
		if err != nil {
			return err
		}

		if sp.config == nil {
			return errors.Errorf("Scheduler with id %s has nil config.", r.SchedulerId)
		}

		for _, n := range r.Notifications {
			var t reconciler.TaskUpdate_Type
			var ok bool
			if t, ok = toTaskState(n.Task.State); !ok {
				// TODO(akeshet): Return an error about unknown notification state.
				logging.Warningf(ctx, "Received notification with unhandled state %s.", n.Task.State)
				continue
			}

			// ProvisionableLabels attribute is only relevant for Taskupdate_New type updates,
			// in which case it is computed below.
			var provisionableLabels []string

			// Validations and computations for new tasks.
			if t == reconciler.TaskUpdate_NEW {
				if n.Task == nil {
					return errors.Errorf("Received new-task notification that was missing task spec.")
				}

				if err = ensureEligible(n, sp.config); err != nil {
					return err
				}

				if provisionableLabels, err = getProvisionableLabels(n); err != nil {
					return err
				}
			}

			update := &reconciler.TaskUpdate{
				// TODO(akeshet): implement me. This will be based upon task tags.
				AccountId: "",
				// TODO(akeshet): implement me properly. This should be a separate field
				// of the task state, not the notification time.
				EnqueueTime:         n.Time,
				ProvisionableLabels: provisionableLabels,
				RequestId:           n.Task.Id,
				Time:                n.Time,
				Type:                t,
				WorkerId:            n.Task.BotId,
			}
			if err := sp.reconciler.Notify(ctx, sp.scheduler, update); err != nil {
				return err
			}
			logging.Debugf(ctx, "To scheduler with id %s, applied task update %+v", r.SchedulerId, update)
		}
		logState(ctx, sp.scheduler.State)
		return save(ctx, sp)
	}

	if err := datastore.RunInTransaction(ctx, doNotify, nil); err != nil {
		return nil, err
	}
	return &swarming.NotifyTasksResponse{}, nil
}

// ensureEligible ensures that a new task is eligible to run in the given scheduler pool, and returns
// an error otherwise.
func ensureEligible(n *swarming.NotifyTasksItem, c *qscheduler.SchedulerPoolConfig) error {
	nSlices := len(n.Task.Slices)
	if nSlices == 0 {
		return errors.Errorf("Ineligible task: 0 slices; at least 1 slice is required.")
	}
	// Note: We use the dimensions from the last slice, which will be the smallest dimension set of
	// any of the slices, to ensure that the pool dimensions are still a subset of the task dimensions.
	diff := differenceOf(c.Labels, n.Task.Slices[nSlices-1].Dimensions)
	if len(diff) != 0 {
		return errors.Errorf("Ineligible task, final slice is missing required dimensions for this scheduler: %v", diff)
	}
	return nil
}

// getProvisionableLabels determines the provisionable labels for a given task,
// based on the dimensions of its slices.
func getProvisionableLabels(n *swarming.NotifyTasksItem) ([]string, error) {
	switch len(n.Task.Slices) {
	case 1:
		return []string{}, nil
	case 2:
		dims0 := n.Task.Slices[0].Dimensions
		dims1 := n.Task.Slices[1].Dimensions
		if !isSubsetOf(dims1, dims0) {
			return nil, errors.Errorf("Invalid slice dimensions; task's 2nd slice dimensions are not a subset of 1st slice dimensions.")
		}

		set0 := stringset.NewFromSlice(dims0...)
		set1 := stringset.NewFromSlice(dims1...)
		var provisionable sort.StringSlice
		provisionable = set0.Difference(set1).ToSlice()
		provisionable.Sort()
		return provisionable, nil
	default:
		return nil, errors.Errorf("Invalid slice count %d; quotascheduler only supports 1-slice or 2-slice tasks.", len(n.Task.Slices))
	}
}

func toTaskState(s swarming.TaskState) (reconciler.TaskUpdate_Type, bool) {
	// These cases appear the same order as they are defined in swarming/proto/tasks.proto
	// If you add any cases here, please preserve their in-order appearance.
	switch s {
	case swarming.TaskState_RUNNING:
		return reconciler.TaskUpdate_ASSIGNED, true
	case swarming.TaskState_PENDING:
		return reconciler.TaskUpdate_NEW, true
	// The following states all translate to to "ABORTED", because they are all equivalent
	// to the task being neither running nor enqueued.
	case swarming.TaskState_EXPIRED:
		fallthrough
	case swarming.TaskState_TIMED_OUT:
		fallthrough
	case swarming.TaskState_BOT_DIED:
		fallthrough
	case swarming.TaskState_CANCELED:
		fallthrough
	case swarming.TaskState_COMPLETED:
		fallthrough
	case swarming.TaskState_KILLED:
		fallthrough
	case swarming.TaskState_NO_RESOURCE:
		return reconciler.TaskUpdate_ABORTED, true

	// Invalid state.
	default:
		return reconciler.TaskUpdate_NULL, false
	}
}

func logState(ctx context.Context, s *scheduler.State) {
	logging.Debugf(ctx, "Scheduler has %d queued tasks, %d workers.", len(s.QueuedRequests), len(s.Workers))
}

// Returns true iff all elements of first argument are elements of second argument.
func isSubsetOf(a []string, b []string) bool {
	set1 := stringset.NewFromSlice(a...)
	set2 := stringset.NewFromSlice(b...)
	flaws := set1.Difference(set2)
	return flaws.Len() == 0
}

// Returns a slice containing all elements of first argument that were not present in second argument.
func differenceOf(a []string, b []string) []string {
	set1 := stringset.NewFromSlice(a...)
	set2 := stringset.NewFromSlice(b...)
	return set1.Difference(set2).ToSlice()
}