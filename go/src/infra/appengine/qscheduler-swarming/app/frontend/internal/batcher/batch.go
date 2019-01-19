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

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// batch implements a single batch of notify and assign requests, in which all
// the notify requests run prior to all the assign requests.
type batch struct {
	// id is the scheduler id.
	id string

	// done is closed to indicate that the batch has finished executing, and all
	// its results are ready for reading.
	done chan bool

	// start is closed to indicate that the batch should start executing.
	start chan bool

	// notify is a slice of all Notify requests in the batch.
	notify []operations.Operation

	// assign is a slice of all Assign requests in the batch.
	assign []operations.Operation

	// notifyResponses is a slice of Notify responses or errors.
	notifyResponses []errorAble

	// assignResponses is a slice of Assign responses or errors.
	assignResponses []errorAble

	// masterResponse is the response object corresponding to whichever request
	// is the master of this batch, which is the request whose context the batch
	// will run in.
	masterResponse errorAble

	// writeBlock is used for testing purposes, to block simulate blocking of
	// datastore writes.
	writeBlock <-chan bool
}

// Prepare prepares the batch to be executed in the given context.
//
// This call blocks until execution has completed or the context is cancelled,
// so it should be run in its own goroutine.
func (b *batch) Prepare(ctx context.Context) {
	defer close(b.done)
	select {
	case <-ctx.Done():
		a := errors.Annotate(ctx.Err(), "the master context for this batch died")
		b.AllResultsError(status.Error(codes.Internal, a.Err().Error()))
		b.MasterRequestError(ctx.Err())
	case <-b.start:
		b.execute(ctx)
	}
}

// Start begins execution of the batch.
func (b *batch) Start() {
	close(b.start)
}

// Done returns a channel that closes when the batch has completed execution.
//
// After execution has completed, all results produced by the batch are valid
// to read from.
func (b *batch) Done() <-chan bool {
	return b.done
}

// Notify adds a notify operation to the batch.
func (b *batch) Notify(op operations.Operation, result *operations.NotifyResult) {
	b.notify = append(b.notify, op)
	b.notifyResponses = append(b.notifyResponses, result)
}

// Assign adds an assign operation to the batch.
func (b *batch) Assign(op operations.Operation, result *operations.AssignResult) {
	b.assign = append(b.assign, op)
	b.assignResponses = append(b.assignResponses, result)
}

// newBatch creates a new batch for the given scheduler id.
//
// master should be the result object corresponding to the master request
// for this batch (the request in whose context the batch will be Launched)
//
// writeBlock should be non-nil only for tests; if non nil, it will simulate
// blocks on datastore writes and let write through only when an item is sent
// on the channel.
func newBatch(id string, master errorAble, writeBlock <-chan bool) *batch {
	return &batch{
		id:             id,
		done:           make(chan bool),
		start:          make(chan bool),
		masterResponse: master,
		writeBlock:     writeBlock,
	}
}

type errorAble interface {
	SetError(error)
}

// execute executes the given batch in the given context.
//
// Any errors or responses that are produced during execution are stored on
// the batch's result objects.
func (b *batch) execute(ctx context.Context) {
	allOperations := append(b.notify, b.assign...)
	allResults := make([]errorAble, 0, len(allOperations))
	allResults = append(allResults, b.notifyResponses...)
	allResults = append(allResults, b.assignResponses...)

	runner := func(ctx context.Context) error {
		// Read
		sp, err := entities.Load(ctx, b.id)
		if err != nil {
			return err
		}

		// Modify
		for currentIndex, currentOp := range allOperations {
			err := currentOp(ctx, sp)
			if err != nil {
				// A single-operation error occurred. Store that error
				// to the responsible operation, and store a transient
				// error to all other operations.
				for i, r := range allResults {
					if i != currentIndex {
						a := errors.Annotate(err, "error occurred on a separate request in batch")
						r.SetError(status.Error(codes.Internal, a.Err().Error()))
					} else {
						r.SetError(err)
					}
				}
				// Terminate the transaction now, with no batch-wide error.
				return nil
			}
		}

		// Write
		if err := entities.Save(ctx, sp); err != nil {
			return err
		}

		return nil
	}

	if err := datastore.RunInTransaction(ctx, runner, nil); err != nil {
		// A batch-wide error occurred. Store it on all results.
		b.AllResultsError(err)
	}

	if b.writeBlock != nil {
		<-b.writeBlock
	}
}

// AllResultsError stores the given error to all of the batch's results.
func (b *batch) AllResultsError(err error) {
	for _, r := range b.assignResponses {
		r.SetError(err)
	}
	for _, r := range b.notifyResponses {
		r.SetError(err)
	}
}

// MasterRequestError stores the given error the result for the master
// request of this batch (the request whose context the batch executes in).
func (b *batch) MasterRequestError(err error) {
	b.masterResponse.SetError(err)
}
