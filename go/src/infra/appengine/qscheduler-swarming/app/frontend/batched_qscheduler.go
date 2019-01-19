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

package frontend

import (
	"context"
	"sync"

	swarming "infra/swarming"
)

type BatchController struct {
	batcherMap map[string] *Batcher
	batcherMapLock sync.RWMutex
}

func newcontroller() *BatchController {
	return &BatchController{
		batcherMap: make(map[string]*Batcher),
	}
}

// getBatcher determines the Batcher (or creates one if necessary) for a given schedulerID
// in a threadsafe way.
func (c *BatchController) getBatcher(schedulerID string) *Batcher{
	c.batcherMapLock.RLock()
	b, ok := c.batcherMap[schedulerID]
	c.batcherMapLock.RUnlock()
	if ok {
		return b
	}

	// Batcher didn't exist. Try read-then-create again with a writelock.
	defer c.batcherMapLock.Unlock()
	c.batcherMapLock.Lock()
	b, ok = c.batcherMap[schedulerID]
	if !ok {
		b = &Batcher{id: schedulerID}
		c.batcherMap[schedulerID] = b
	}
	return b
}

type batch struct {
	closed chan bool
	notify []*swarming.NotifyTasksRequest
	assign []*swarming.AssignTasksRequest

	result batchResult
}

func (b *batch) Done() <-chan bool {
	return b.closed
}

func (b *batch) Execute() {
	// Do a bunch of stuff.
	// Execute batch.
	// Fanout results.
	b.result.assign = make([]*swarming.AssignTasksResponse, len(b.assign))
	b.result.notify = make([]*swarming.NotifyTasksResponse, len(b.assign))

	// Notify all waiters that we're done.
	close(b.closed)
}

func newBatch() *batch {
	return &batch{
		closed: make(chan bool),
	}
}

type batchResult struct {
	notify []*swarming.NotifyTasksResponse
	assign []*swarming.AssignTasksResponse
}

func (b *batch) appendAssign(r *swarming.AssignTasksRequest) (resultIndex int) {
	b.assign = append(b.assign, r)
	return len(b.assign) - 1
}

type Batcher struct {
	// id is the datastore id of the QSchedulerState entity that this
	// instance controls.
	id string

	// lock to be held when accessing or modifying nextBatch
	batchLock sync.Mutex
	// currentBatch is the currently executing batch
	currentBatch *batch
	// nextBatch is the next batch to execute
	nextBatch *batch
}

func (b *Batcher) innerAssign(ctx context.Context, r *swarming.AssignTasksRequest) (usedBatch *batch, resultIndex int) {
	b.batchLock.Lock()
	defer b.batchLock.Unlock()
	if b.nextBatch == nil {
		b.nextBatch = newBatch()
	}
	usedBatch = b.nextBatch
	resultIndex = usedBatch.appendAssign(r)

	if b.currentBatch == nil {
		b.currentBatch = b.nextBatch
		b.nextBatch = nil
		execBatch := b.currentBatch
		go func() {
			execBatch.Execute()
			b.currentBatch = nil
		}()
	}

	return usedBatch, resultIndex
}


func (b *Batcher) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	usedBatcher, rIndex := b.innerAssign(ctx, r)
	select {
	case <-ctx.Done():
			return nil, ctx.Err()
	case <-usedBatcher.Done():
			// Determine error if necessary...
			return usedBatcher.result.assign[rIndex], nil
	}
}

func (b *Batcher) NotifyTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.NotifyTasksResponse, error) {
	return nil, nil
}
