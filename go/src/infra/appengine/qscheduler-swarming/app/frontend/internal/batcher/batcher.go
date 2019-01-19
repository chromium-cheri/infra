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

// Package batcher implements a request batcher for Notify and Assign requests.
//
// Usage:
//
// b := batcher.New("scheduler1")
// b.Start()
//
// //... concurrently, from frontend Notify handlers for "scheduler1"...
// return b.NotifyTasks(ctx, notifyRequest1)
//
// //... concurrently, from frontend Assign handlers for "scheduler1"...
// return b.AssignTasks(ctx, notifyRequest1)
//
// //... eventually, during application cleanup ...
// b.Close()
// // all requests are handled.
package batcher

import (
	"context"
	"fmt"
	"sync"

	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"
	swarming "infra/swarming"
)

// Batcher implements request batching for Notify and Assign requests.
//
// Requests within a batch are handled in a single read-modify-write
// transaction, with Notify requests being handled prior to Assign requests.
//
// All public methods of Batcher are threadsafe.
type Batcher struct {
	// done is closed to indicate that the Batcher has finished closing.
	done chan struct{}

	// batches is the channel of batches to be processed.
	batches chan *batch

	// requests is the channel of operations to be run.
	requests chan *batchedOperation

	// schedulerID is the id of the scheduler that operations will run against.
	schedulerID string

	// startOnce ensures the batcher is only started once.
	startOnce sync.Once

	// Test fixtures.

	// tBatchWait receives a single write upon each request being included in a
	// batch.
	tBatchWait chan struct{}

	// tBatchClose (if non nil) receives a single write prior to each batch
	// being closed.
	tBatchClose chan struct{}
}

// New creates a new Batcher for the given schedulerID.
//
// Sending any requests to the batcher for a different schedulerID will panic.
func New(schedulerID string) *Batcher {
	b := NewForTest(schedulerID)
	b.closeFixtureChannels()
	return b
}

// Start starts a batcher (if it hasn't been started already).
//
// It returns immediately.
func (b *Batcher) Start() {
	b.startOnce.Do(func() {
		go b.createBatches()
		go b.startBatches()
	})
}

// Close closes a batcher, and waits for it to finish closing.
//
// Any requests that were previously enqueued to this batcher
// will be allowed to complete. Attempting to send any new requests
// to this batcher after calling Close will panic.
func (b *Batcher) Close() {
	b.closeFixtureChannels()
	close(b.requests)
	<-b.done
}

// NotifyTasks runs the given request within a batch of other concurrent requests.
func (b *Batcher) NotifyTasks(ctx context.Context, r *swarming.NotifyTasksRequest) (*swarming.NotifyTasksResponse, error) {
	if r.SchedulerId != b.schedulerID {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.schedulerID))
	}
	op, result := operations.NotifyTasks(r)
	done := b.runOperation(ctx, op, result, priorityNotify)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
		return result.Response, result.Error
	}
}

// AssignTasks runs the given request within a batch of other concurrent requests.
func (b *Batcher) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	if r.SchedulerId != b.schedulerID {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.schedulerID))
	}
	op, result := operations.AssignTasks(r)
	done := b.runOperation(ctx, op, result, priorityAssign)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-done:
		return result.Response, result.Error
	}
}

// createBatches creates new batches indefinitely, as needed.
func (b *Batcher) createBatches() {
	defer close(b.batches)

	for r := range b.requests {
		nb := newBatch(b.schedulerID, r)
		nb.Build(r.ctx, b.requests)
		<-b.tBatchClose

		// This blocks until nb stops building and becomes the currently
		// running batch.
		b.batches <- nb
	}
}

// startBatches starts batches and awaits their completion.
func (b *Batcher) startBatches() {
	defer close(b.done)
	for toStart := range b.batches {
		toStart.Start()
		<-toStart.Done()
	}
}

// runOperation runs the given operation within a batch.
//
// Within a batch, operations are ordered by priority.
//
// runOperation returns a channel that closes once the operation has completed,
// after which it is allowed to read its result.
func (b *Batcher) runOperation(ctx context.Context, op operations.Operation, result errorAble, priority batchPriority) (wait <-chan struct{}) {
	dc := make(chan (<-chan struct{}))
	bo := &batchedOperation{
		ctx:        ctx,
		priority:   priority,
		doneReturn: dc,
		op:         op,
		resp:       result,
	}

	b.requests <- bo

	// This blocks until the request has been included in a batch.
	done := <-dc

	<-b.tBatchWait


	return done
}

// TestFixtures

// NewForTest creates a Batcher for testing purposes.
//
// On a batcher instance created with NewForTest, the batcher requires calls
// to TWait and TStart to allow requests to be enqueued and for batches
// to start.
func NewForTest(schedulerID string) *Batcher {
	return &Batcher{
		batches:     make(chan *batch),
		requests:    make(chan *batchedOperation),
		done:        make(chan struct{}),
		schedulerID: schedulerID,

		tBatchClose: make(chan struct{}),
		tBatchWait:  make(chan struct{}),
	}
}

// TBatchWait blocks until the given number of requests have been included in
// a batch.
//
// This is to be used only by tests, on Batcher instances created with
// NewForTest. Otherwise, this method panics.
func (b *Batcher) TBatchWait(requests int) {
	for i := 0; i < requests; i++ {
		b.tBatchWait <- struct{}{}
	}
}

// TBatchClose allows the currently building batch to stop building and start executing.
//
// This is to be used only by tests, on Batcher instances created with
// NewForTest. Otherwise, this method panics.
func (b *Batcher) TBatchClose() {
	b.tBatchClose <- struct{}{}
}

// closeFixtureChannels closes all the channels related to the test fixture
// for Batcher. This causes Batcher to behave as though there were no test
// fixture.
func (b *Batcher) closeFixtureChannels() {
	close(b.tBatchClose)
	close(b.tBatchWait)
}
