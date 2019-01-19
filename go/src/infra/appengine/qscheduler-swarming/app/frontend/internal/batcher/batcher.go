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

	// writeBlock is only non-nil for test instances of Batcher created by
	// NewForTest, and only used by tests. It is used to simulate blocks on datastore writes.
	writeBlock chan bool

	waitGroup *sync.WaitGroup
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
	b.writeBlock = make(chan bool)
	return b
}

// TWrite is to be used only by tests, on a Batcher instance created by NewForTest.
// It unblocks the next open datastore write for this batcher.
func (b *Batcher) TWrite() {
	b.writeBlock <- true
}

// TWait is to be used only by tests.
//
// This informs the batcher to expect n requests to be included in the batch,
// and returns a waiting function that will block until this many requests
// are included in a batch.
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

// createNextBatch creates the next batch and launches a goroutine that will eventually
// execute it in the provided context.
//
// Not threadsafe, should only be called by a holder of b.nextLock.
func (b *Batcher) createNextBatch(ctx context.Context, master errorAble) *batch {
	next := newBatch(b.id, master, b.writeBlock)
	// Launch a a goroutine to eventually execute the next batch,
	// as soon as the next batch is possible to run.
	go func(batch *batch) {
		defer b.startNextBatch()
		batch.Launch(ctx)
	}(next)

	return next
}

// bootstrap promotes nextBatch to currentBatch immediately and starts it,
// if there is no currently running batch.
//
// Not threadsafe, should only be called by a holder of b.nextLock.
func (b *Batcher) bootstrap() {
	if b.currentBatch == nil && b.nextBatch != nil {
		b.currentBatch = b.nextBatch
		b.nextBatch = nil
		b.currentBatch.Start()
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
	b.currentBatch = nil
	b.bootstrap()
}

// assign runs the given request in a batch.
func (b *Batcher) assign(ctx context.Context, r *swarming.AssignTasksRequest) (<-chan bool, *operations.AssignResult) {
	op, result := operations.AssignTasks(r)

	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx, result)
	}

	b.nextBatch.Assign(op, result)

	wait := b.nextBatch.Done()

	if b.waitGroup != nil {
		b.waitGroup.Done()
	}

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
	op, result := operations.NotifyTasks(r)

	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx, result)
	}

	b.nextBatch.Notify(op, result)
	wait := b.nextBatch.Done()

	if b.waitGroup != nil {
		b.waitGroup.Done()
	}

	b.bootstrap()

	return wait, result
}

// NotifyTasks runs the given request within a batch of other concurrent requests.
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
