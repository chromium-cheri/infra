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
	"fmt"
	"sync"

	"github.com/pkg/errors"

	"infra/appengine/qscheduler-swarming/app/entities"
	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"

	"go.chromium.org/gae/service/datastore"

	swarming "infra/swarming"
)

// Batcher implements request batching for Notify and Assign tasks for a single
// datastore instance (e.g. a single qscheduler pool).
type Batcher struct {
	// id is the scheduler ID for all requests in this batch. Sending any requests to this batcher
	// that do not match this scheduler id will panic.
	id string

	// nextLock should be acquired prior to accessing or modifying nextBatch or currentBatch
	nextLock     sync.Mutex
	nextBatch    *batch
	currentBatch *batch

	// testUnblockWrite is only non-nil for test instances of Batcher created by
	// NewForTest, and only used by tests. It is used to simulate blocks on datastore writes.
	testUnblockWrite chan bool
}

// New creates a new Batcher.
func New(schedulerID string) *Batcher {
	return &Batcher{
		id: schedulerID,
	}
}

// NewForTest creates a new Batcher for testing purposes. In testing mode, Batches will not finish
// writing until W() is called on the batcher.
func NewForTest(schedulerID string) *Batcher {
	b := New(schedulerID)
	b.testUnblockWrite = make(chan bool)
	return b
}

// W is to be used only by tests, on a Batcher instance created by NewForTest.
// It unblocks the next open datastore wrote for this batcher.
func (b *Batcher) W() {
	b.testUnblockWrite <- true
}

// createNextBatch creates the next batch and launches a goroutine that will eventually
// execute it in the provided context.
//
// Not threadsafe, should only be called by a holder of b.nextLock.
func (b *Batcher) createNextBatch(ctx context.Context) *batch {
	next := newBatch(b.id)
	// Set up a goroutine to execute the next batch, that will run in the current requests context
	// as soon as the next batch is possible to run.
	go func() {
		defer close(next.done)
		defer b.startNextBatch()
		select {
		case <-ctx.Done():
			// TODO(akeshet): wrap this better.
			next.AllResultsError(errors.New("context died on master"))
			next.MasterRequestError(ctx.Err())
		case <-next.start:
			next.Execute(ctx, b.testUnblockWrite)
		}
	}()
	return next
}

// bootstrap promotes nextBatch to currentBatch immediately and starts it,
// if there is no currently running batch.
//
// Not threadsafe, should only be called by a holder of b.nextLock.
func (b *Batcher) bootstrap() {
	if b.currentBatch == nil {
		// There was no current batch; immediately promote nextBatch without waiting.
		b.currentBatch = b.nextBatch
		b.nextBatch = nil
		close(b.currentBatch.start)
	}
}

// startNextBatch promotes nextBatch to currentBatch, and starts running it
// (if it exists).
//
// If nextBatch doesn't exist, this safely does nothing.
//
// This should only be called from either the goroutine where the current batch is running.
func (b *Batcher) startNextBatch() {
	b.nextLock.Lock()
	defer b.nextLock.Unlock()
	b.bootstrap()
}

// assign runs the given request in a batch.
func (b *Batcher) assign(ctx context.Context, r *swarming.AssignTasksRequest) (<-chan bool, *operations.AssignResult) {
	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx)
	}

	op, result := operations.AssignTasks(r)

	b.nextBatch.assign = append(b.nextBatch.assign, op)
	b.nextBatch.assignResponse = append(b.nextBatch.assignResponse, result)
	wait := b.nextBatch.done

	b.bootstrap()

	return wait, result
}

// AssignTasks runs the given request within a batch of other concurrent requests.
func (b *Batcher) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	if r.SchedulerId != b.id {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.id))
	}
	wait, result := b.assign(ctx, r)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-wait:
		return result.Response, result.Error
	}
}

// notify runs the given request in a batch.
func (b *Batcher) notify(ctx context.Context, r *swarming.NotifyTasksRequest) (<-chan bool, *operations.NotifyResult) {
	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx)
	}

	op, result := operations.NotifyTasks(r)
	b.nextBatch.notify = append(b.nextBatch.notify, op)
	b.nextBatch.notifyResponse = append(b.nextBatch.notifyResponse, result)
	wait := b.nextBatch.done

	b.bootstrap()

	return wait, result
}

// NotifyTasks runs the given request within a batch of other concurrent requests.
func (b *Batcher) NotifyTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.NotifyTasksResponse, error) {
	if r.SchedulerId != b.id {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.id))
	}
	return nil, nil
}

type notifyResponseOrError struct {
	resp *swarming.NotifyTasksResponse
	err  error
}

type assignResponseOrError struct {
	resp *swarming.AssignTasksResponse
	err  error
}

type batch struct {
	// id is the scheduler id.
	id string

	// done is closed to indicate that the batch has finished executing, and all its
	// results are ready to read.
	done chan bool

	// start is closed to indicate that the batch should start executing.
	start chan bool

	// notify is a slice of all Notify requests in the batch.
	notify []operations.Operation

	// assign is a slice of all Assign requests in the batch.
	assign []operations.Operation

	// notifyResponse is a slice of Notify responses or errors.
	notifyResponse []errorAble

	// assignResponse is a slice of Assign responses or errors.
	assignResponse []errorAble

	// masterResponse is the response object corresponding to whichever request
	// is the "master" of this batch, which is the request whose context the batch
	// will run in.
	masterResponse errorAble
}

func newBatch(id string) *batch {
	return &batch{
		id:    id,
		done:  make(chan bool),
		start: make(chan bool),
	}
}

type errorAble interface {
	SetError(error)
}

// Execute executes the given batch. If any errors or responses are stored
// on the batch's result objects, rather than returned.
func (b *batch) Execute(ctx context.Context, testUnblockWrite <-chan bool) {
	allOperations := append(b.notify, b.assign...)
	allResults := make([]errorAble, 0, len(allOperations))
	allResults = append(allResults, b.notifyResponse...)
	allResults = append(allResults, b.assignResponse...)

	runner := func(ctx context.Context) (err error) {
		sp, err := entities.Load(ctx, b.id)
		if err != nil {
			return err
		}

		for currentIndex, currentOp := range allOperations {
			err := currentOp(ctx, sp)
			if err != nil {
				// A single-operation error occurred. Store that error
				// to the responsible operation, and store a transient
				// error to all other operations.
				for i, r := range allResults {
					if i != currentIndex {
						// TODO: wrap this better.
						r.SetError(errors.New(err.Error()))
					} else {
						r.SetError(err)
					}
				}
				// Terminate the transaction now, with no batch-wide error.
				return nil
			}
		}

		if err := entities.Save(ctx, sp); err != nil {
			return err
		}

		return nil
	}

	if err := datastore.RunInTransaction(ctx, runner, nil); err != nil {
		// A batch-wide error occurred. Store it on all results.
		b.AllResultsError(err)
	}

	if testUnblockWrite != nil {
		<-testUnblockWrite
	}
}

// AllResultsError stores the given error to all of the batch's results.
func (b *batch) AllResultsError(err error) {
	for _, r := range b.assignResponse {
		r.SetError(err)
	}
	for _, r := range b.notifyResponse {
		r.SetError(err)
	}
}

// MasterRequestError stores the given error the result for the master
// request of this batch (the request whose context the batch executes in).
func (b *batch) MasterRequestError(err error) {
	b.masterResponse.SetError(err)
}