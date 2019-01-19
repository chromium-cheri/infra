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
	//"google.golang.org/grpc/codes"
	//"google.golang.org/grpc/status"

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

// batchOperation encapsulates a single operation to be batched.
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

	// op is the Operation to be run.
	op operations.Operation

	// resp is the result handle for the operation.
	resp errorAble

	// batchPriority is the priority within the batch to run the operation.
	// Operations will be run within in the batch in ascending priority order.
	//
	// Must be one of: priorityNotify, priorityAssign.
	priority batchPriority

	// doneReturn is the channel over which the the operation's Done channel
	// will be sent, once the operation is included in a batch.
	doneReturn chan<- <-chan struct{}
}

// batch encapsulates a batch of operations.
type batch struct {
	// ops is the set of operations already included in the batch.
	ops [nPriorities][]*batchedOperation

	// start is closed to indicate the batch should stop building and start
	// executing.
	start chan struct{}

	// done is closed to indicate the batch has finished (either by finishing
	// execution or being cancelled).
	done chan struct{}

	// schedulerID is the scheduler this batch will run against.
	schedulerID string

	// masterResult is the result handle for the master request of this batch
	// (which is the request whose context the entire batch runs in).
	masterResult errorAble
}

// Starts starts executing the batch.
func (b *batch) Start() {
	close(b.start)
}

// Done returns a channel that indicates when the batch is finished.
//
// A batch may be finished either due to finishing executing, or its
// master context being cancelled during Building phase.
//
// Once a batch is Done, all results from the batch are valid to read.
func (b *batch) Done() <-chan struct{} {
	return b.done
}

// Build opens the batch to start accumulating requests.
//
// Requests will eventually run in the provided context.
func (b *batch) Build(ctx context.Context, input <-chan *batchedOperation) {
	go func() {
		defer close(b.done)
		for {
			select {
			case o := <-input:
				if (o == nil) {
					// The controlling batcher is closing. Execute this batch as is.
					b.execute(ctx)
					return
				}
				b.append(o)
			case <-ctx.Done():
				b.AllResultsError(errors.New("master context of batch was cancelled"))
				b.MasterError(ctx.Err())
				return
			case <-b.start:
				b.execute(ctx)
				return
			}
		}
	}()
}

// newBatch creates a new batch with the given schedulerID and master operation.
//
// The master operation is the one in whose context the batch will run.
func newBatch(schedulerID string, master *batchedOperation) *batch {
	b := &batch{
		start:        make(chan struct{}),
		done:         make(chan struct{}),
		schedulerID:  schedulerID,
		masterResult: master.resp,
	}
	b.append(master)
	return b
}

// append appends an operation to the batch.
func (b *batch) append(o *batchedOperation) {
	b.ops[o.priority] = append(b.ops[o.priority], o)
	o.doneReturn <- b.done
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
		for _, opSlice := range b.ops {
			for _, op := range opSlice {
				currentOp := op.op
				// currentOp is a closure, and will write its results to the
				// appropriate result instance when it is executed.
				err := currentOp(ctx, schedulerStateEntity)
				if err != nil {
					// A single-operation error occurred. Store that error
					// to the responsible operation, and store a transient
					// error to all other operations.
					b.AllResultsError(errors.New("batch failed due to error on different request"))

					op.resp.SetError(err)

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
	for _, opSlice := range b.ops {
		for _, op := range opSlice {
			op.resp.SetError(err)
		}
	}
}

// MasterError sets the given error to the master result handle of the batch.
func (b *batch) MasterError(err error) {
	b.masterResult.SetError(err)
}
