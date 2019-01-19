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
	"time"

	"infra/appengine/qscheduler-swarming/app/entities"
	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"

	"go.chromium.org/gae/service/datastore"

	swarming "infra/swarming"

	"infra/qscheduler/qslib/tutils"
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
			// kill the batch with an error, the master request for it timed out.
		case <-next.start:
			next.Execute(ctx, b.testUnblockWrite)
			// execute the batch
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
func (b *Batcher) assign(ctx context.Context, r *swarming.AssignTasksRequest) (wait <-chan bool, resp *assignResponseOrError) {
	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx)
	}

	b.nextBatch.assign = append(b.nextBatch.assign, r)
	resp = &assignResponseOrError{}
	b.nextBatch.assignResponse = append(b.nextBatch.assignResponse, resp)
	wait = b.nextBatch.done

	b.bootstrap()

	return wait, resp
}

// AssignTasks runs the given request within a batch of other concurrent requests.
func (b *Batcher) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	if r.SchedulerId != b.id {
		panic(fmt.Sprintf("request scheduler id %s didn't match batcher id %s", r.SchedulerId, b.id))
	}
	wait, response := b.assign(ctx, r)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-wait:
		return response.resp, response.err
	}
}

// notify runs the given request in a batch.
func (b *Batcher) notify(ctx context.Context, r *swarming.NotifyTasksRequest) (wait <-chan bool, resp *notifyResponseOrError) {
	b.nextLock.Lock()
	defer b.nextLock.Unlock()

	if b.nextBatch == nil {
		b.nextBatch = b.createNextBatch(ctx)
	}

	b.nextBatch.notify = append(b.nextBatch.notify, r)
	resp = &notifyResponseOrError{}
	b.nextBatch.notifyResponse = append(b.nextBatch.notifyResponse, resp)
	wait = b.nextBatch.done

	b.bootstrap()

	return wait, resp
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
	notify []*swarming.NotifyTasksRequest

	// assign is a slice of all Assign requests in the batch.
	assign []*swarming.AssignTasksRequest

	// notifyResponse is a slice of Notify responses or errors.
	notifyResponse []*notifyResponseOrError

	// assignResponse is a slice of Assign responses or errors.
	assignResponse []*assignResponseOrError
}

func newBatch(id string) *batch {
	return &batch{
		id:    id,
		done:  make(chan bool),
		start: make(chan bool),
	}
}

func (b *batch) Execute(ctx context.Context, testUnblockWrite <-chan bool) {
	flattenedNotify := &swarming.NotifyTasksRequest{SchedulerId: b.id}
	for _, n := range b.notify {
		flattenedNotify.Notifications = append(flattenedNotify.Notifications, n.Notifications...)
	}
	flattenedAssign := &swarming.AssignTasksRequest{SchedulerId: b.id}

	// TODO(akeshet): figure out the right Assign time to use; probably the earliest among all the batched requests
	// but then we need to possible restrict the time range of allowed requets in a batch.
	// In the meantime, arbitrarily use current time (but this is probably wrong in the long term...).
	flattenedAssign.Time = tutils.TimestampProto(time.Now())

	for _, a := range b.assign {
		flattenedAssign.IdleBots = append(flattenedAssign.IdleBots, a.IdleBots...)
	}

	flatNotifyOperation, notifyResponsePointer := operations.NotifyTasks(flattenedNotify)
	flatAssignOperation, assignResponsePointer := operations.AssignTasks(flattenedAssign)

	runner := func(ctx context.Context) error {
		sp, err := entities.Load(ctx, b.id)
		if err != nil {
			return err
		}

		if err = flatNotifyOperation(ctx, sp); err != nil {
			return err
		}

		if err = flatAssignOperation(ctx, sp); err != nil {
			return err
		}

		if err := entities.Save(ctx, sp); err != nil {
			return err
		}

		return nil
	}

	err := datastore.RunInTransaction(ctx, runner, nil)

	if testUnblockWrite != nil {
		<-testUnblockWrite
	}

	// Fanout results.
	// Notify responses are currently always empty anyway, so this is simple.
	for _, resp := range b.notifyResponse {
		resp.err = err
		resp.resp = *notifyResponsePointer
	}
	// For Assign responses, we must give the correct worker responses to the correct requests.
	botResponses := make(map[string]*swarming.TaskAssignment)
	assignResponse := *assignResponsePointer
	for _, a := range assignResponse.Assignments {
		botResponses[a.BotId] = a
	}
	for i, resp := range b.assignResponse {
		req := b.assign[i]
		resp.err = err
		resp.resp = &swarming.AssignTasksResponse{}
		for _, idleBot := range req.IdleBots {
			if assignment, ok := botResponses[idleBot.BotId]; ok {
				resp.resp.Assignments = append(resp.resp.Assignments, assignment)
			}
		}
	}
}
