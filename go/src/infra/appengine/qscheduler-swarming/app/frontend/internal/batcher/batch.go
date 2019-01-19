// Copyright 2019 The LUCI Authors.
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

package batcher

import (
	"context"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"

	"infra/appengine/qscheduler-swarming/app/entities"
	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"
)

type errorAble interface {
	SetError(error)
}

type batchPriority int

const (
	nPriorities                  = 2
	priorityNotify batchPriority = 0
	priorityAssign batchPriority = 1
)

// batchedOperation encapsulates a single operation to be batched.
type batchedOperation struct {
	// ctx is the context of the originating request for this operation.
	//
	// It is examined and used only for the first operation of a batch, to be
	// used as the context that the entire batch runs in.
	//
	// Note: storing a context on a struct is discouraged by the golang docs;
	// in this case, the context is only being stored in order to be passed
	// through a channel and then be used as a parameter to batch.Build.
	ctx context.Context

	// operation is the Operation to be run.
	operation operations.Operation

	// result is the result handle for the operation.
	result errorAble

	// priority is the priority within the batch to run the operation.
	// Operations will be run within in the batch in ascending priority order.
	//
	// Must be one of: priorityNotify, priorityAssign.
	priority batchPriority

	// enqueued will receive 1 write after this operation has become enqueued.
	//
	// The value of the item sent will be a channel that closes once this
	// operation has execution and its results are safe to read.
	enqueued chan<- <-chan struct{}
}

// batch encapsulates a batch of operations.
type batch struct {
	// operations is (per-priority) collection of operations included in the batch.
	operations [nPriorities][]*batchedOperation

	// schedulerID is the scheduler this batch will run against.
	schedulerID string
}

// append appends an operation to the batch.
func (b *batch) append(bo *batchedOperation) {
	b.operations[bo.priority] = append(b.operations[bo.priority], bo)
}

// execute executes the given batch.
func (b *batch) execute(ctx context.Context) {
	if err := datastore.RunInTransaction(ctx, b.getRunner(), nil); err != nil {
		// A batch-wide error occurred. Store it on all results.
		b.AllResultsError(err)
	}
}

// getRunner gets a runner function to be used in a datastore transaction
// to execute the batch.
func (b *batch) getRunner() func(context.Context) error {
	return func(ctx context.Context) error {
		// Read
		schedulerStateEntity, err := entities.Load(ctx, b.schedulerID)
		if err != nil {
			return err
		}

		// Modify
		for _, opSlice := range b.operations {
			for _, op := range opSlice {
				currentOp := op.operation
				// currentOp is a closure, and will write its results to the
				// appropriate result instance when it is executed.
				err := currentOp(ctx, schedulerStateEntity)
				if err != nil {
					// A single-operation error occurred. Store that error
					// to the responsible operation, and store a transient
					// error to all other operations.
					b.AllResultsError(errors.New("batch failed due to error on different request"))

					op.result.SetError(err)

					// Terminate the batch now, without persisting state.
					return nil
				}
			}
		}

		// Write
		if err := entities.Save(ctx, schedulerStateEntity); err != nil {
			return err
		}

		// Success
		return nil
	}
}

// AllResultsError sets the given error to all result handles in the batch.
func (b *batch) AllResultsError(err error) {
	for _, opSlice := range b.operations {
		for _, op := range opSlice {
			op.result.SetError(err)
		}
	}
}
