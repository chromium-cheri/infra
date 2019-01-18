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

	"infra/appengine/qscheduler-swarming/app/entities"
	swarming "infra/swarming"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/grpc/grpcutil"

	"infra/qscheduler/qslib/scheduler"
)

// WorkerID is a type alias for WorkerID
type WorkerID = scheduler.WorkerID

// RequestID is a type alias for RequestID
type RequestID = scheduler.RequestID

// AccountID is a type alias for AccountID
type AccountID = scheduler.AccountID

// AccountIDTagKey is the key used in Task tags to specify which quotascheduler
// account the task should be charged to.
const AccountIDTagKey = "qs_account"

// UnbatchedQSchedulerServer implements the QSchedulerServer interface, with a simple
// implementation in which each mutating request is handled in its own read-modify-write
// datastore transaction.
//
// Note: This implementation is only expected to scale to ~1QPS of mutating operations.
type UnbatchedQSchedulerServer struct { }

// runSingleOperation returns a read-modify-write function for a single operation; the returned function is suitable
// to be used with datastore.RunInTransaction.
func runSingleOperation(op operation, schedulerID string) func(context.Context) error {
	return func(ctx context.Context) error {
		sp, err := entities.Load(ctx, schedulerID)
		if err != nil {
			return err
		}

		if err = op(ctx, sp); err != nil {
			return err
		}

		if err := entities.Save(ctx, sp); err != nil {
			return err
		}

		return nil
	}
}

// AssignTasks implements QSchedulerServer.
func (s *UnbatchedQSchedulerServer) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (resp *swarming.AssignTasksResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	op, responsePointer := getAssignTasksOperation(r)

	if err := datastore.RunInTransaction(ctx, runSingleOperation(op, r.SchedulerId), nil); err != nil {
		return nil, err
	}

	return *responsePointer, nil
}

// GetCancellations implements QSchedulerServer.
func (s *UnbatchedQSchedulerServer) GetCancellations(ctx context.Context, r *swarming.GetCancellationsRequest) (resp *swarming.GetCancellationsResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	sp, err := entities.Load(ctx, r.SchedulerId)
	if err != nil {
		return nil, err
	}

	c := sp.Reconciler.Cancellations(ctx)
	rc := make([]*swarming.GetCancellationsResponse_Cancellation, len(c))
	for i, v := range c {
		rc[i] = &swarming.GetCancellationsResponse_Cancellation{BotId: v.WorkerID, TaskId: v.RequestID}
	}
	return &swarming.GetCancellationsResponse{Cancellations: rc}, nil
}

// NotifyTasks implements QSchedulerServer.
func (s *UnbatchedQSchedulerServer) NotifyTasks(ctx context.Context, r *swarming.NotifyTasksRequest) (resp *swarming.NotifyTasksResponse, err error) {
	defer func() {
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	op, responsePointer := getNotifyTasksOperation(r)

	if err := datastore.RunInTransaction(ctx, runSingleOperation(op, r.SchedulerId), nil); err != nil {
		return nil, err
	}
	return *responsePointer, nil
}
