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

	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"
	swarming "infra/swarming"
)

// Batcher implements request batching for Notify and Assign tasks.
//
// Requests are handled in a single read-modify-write transaction, with
// Notify requests being handled prior to Assign requests.
type Batcher struct {
	// id is the scheduler ID for all requests in this batch. Sending any
	// requests to this batcher that do not match this scheduler id will panic.
	id string

	// batchLock should be acquired prior to accessing or modifying nextBatch or
	// currentBatch
	batchLock    sync.Mutex
	nextBatch    *batch
	currentBatch *batch

	// writeBlock is only non-nil for test instances of Batcher created by
	// NewForTest, and only used by tests. It is used to simulate blocks on
	// datastore writes.
	writeBlock chan struct{}

	// waitGroup is only non-nil for tests. It is used to allow tests to wait
	// until a stated number of requests have been placed in a batch.
	waitGroup *sync.WaitGroup
}

// New creates a new Batcher.
func New(schedulerID string) *Batcher {
	return &Batcher{
		id: schedulerID,
	}
}

// prepareNextBatch creates and prepares the next batch.
//
// The next batch is prepared in its own goroutine, and will eventually execute
// in the provided context.
//
// Not threadsafe, should only be called by a holder of b.batchLock.
func (b *Batcher) prepareNextBatch(ctx context.Context, master errorAble) *batch {
	next := newBatch(b.id, master, b.writeBlock)

	// Start a a goroutine to for the next batch.
	go func(bt *batch) {
		// This returns only after the batch has finished executing.
		bt.Prepare(ctx)
		// After which, tell the batcher to start the next one.
		b.startNextBatch()
	}(next)

	return next
}

// startNextBatchIfReady ensures there is a running batch, if possible.
//
// Not threadsafe, should only be called by a holder of b.batchLock.
func (b *Batcher) startNextBatchIfReady() {
	if b.currentBatch == nil && b.nextBatch != nil {
		b.currentBatch = b.nextBatch
		b.nextBatch = nil
		b.currentBatch.Start()
	}
}

// startNextBatch promotes nextBatch to currentBatch and starts running it.
//
// If nextBatch doesn't exist, this safely does nothing.
//
// Threadsafe. Should only be called from the goroutine where the current batch
// is running.
func (b *Batcher) startNextBatch() {
	b.batchLock.Lock()
	defer b.batchLock.Unlock()
	b.currentBatch = nil
	b.startNextBatchIfReady()
}

// assign runs the given request in a batch.
//
// Threadsafe.
func (b *Batcher) assign(ctx context.Context, r *swarming.AssignTasksRequest) (<-chan struct{}, *operations.AssignResult) {
	op, result := operations.AssignTasks(r)

	b.batchLock.Lock()
	defer b.batchLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.prepareNextBatch(ctx, result)
	}

	b.nextBatch.Assign(op, result)
	b.itemEnteredBatch()
	wait := b.nextBatch.Done()

	b.startNextBatchIfReady()

	return wait, result
}

// AssignTasks runs the given request within a batch of other concurrent requests.
//
// Threadsafe.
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
//
// Threadsafe.
func (b *Batcher) notify(ctx context.Context, r *swarming.NotifyTasksRequest) (<-chan struct{}, *operations.NotifyResult) {
	op, result := operations.NotifyTasks(r)

	b.batchLock.Lock()
	defer b.batchLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.prepareNextBatch(ctx, result)
	}

	b.nextBatch.Notify(op, result)
	b.itemEnteredBatch()
	wait := b.nextBatch.Done()

	b.startNextBatchIfReady()

	return wait, result
}

// NotifyTasks runs the given request within a batch of other concurrent requests.
//
// Threadsafe.
func (b *Batcher) NotifyTasks(ctx context.Context, r *swarming.NotifyTasksRequest) (*swarming.NotifyTasksResponse, error) {
	if r.SchedulerId != b.id {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.id))
	}
	wait, result := b.notify(ctx, r)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-wait:
		return result.Response, result.Error
	}
}

// Test fixtures.

// NewForTest creates a new Batcher for testing purposes.
//
// In testing mode, batches will not complete their datastore writes until
// TWrite() is called.
func NewForTest(schedulerID string) *Batcher {
	b := New(schedulerID)
	b.writeBlock = make(chan struct{})
	return b
}

// TWrite is to be used only by tests.
//
// On a Batcher instance created by NewForTest, a call to this method
// unblocks a single datastore write for this batcher.
//
// Threadsafe.
func (b *Batcher) TWrite() {
	b.writeBlock <- struct{}{}
}

// TWait is to be used only by tests.
//
// This informs the batcher to expect n requests to be included in a batch,
// and returns a waiting function that will block until this many requests
// are included in a batch.
//
// Not threadsafe.
func (b *Batcher) TWait(n int) func() {
	if b.waitGroup != nil {
		panic("called TWait while previous wait was unfinished")
	}
	b.waitGroup = &sync.WaitGroup{}
	b.waitGroup.Add(n)
	return func() {
		b.waitGroup.Wait()
		b.waitGroup = nil
	}
}

// itemEnteredBatch records (for testing purposes) that an item entered a batch.
//
// Not threadsafe, should only be called by a holder of b.batchLock.
func (b *Batcher) itemEnteredBatch() {
	if b.waitGroup != nil {
		b.waitGroup.Done()
	}
}
