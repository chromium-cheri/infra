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

	"infra/appengine/qscheduler-swarming/app/frontend/internal/operations"

	swarming "infra/swarming"
)

const (
	nPriorities    = 2
	priorityNotify = 0
	priorityAssign = 1
)

type batchedOperation struct {
	// Debate about the merits of storing this context here.
	ctx           context.Context
	op            operations.Operation
	resp          errorAble
	batchPriority int
	doneReturn chan<- <-chan struct{}
}

type batch2 struct {
	input <-chan *batchedOperation
	ops   [nPriorities][]*batchedOperation
	start chan struct{}
	done  chan struct{}
}

func newB2(firstReq *batchedOperation) *batch2 {
	b := &batch2{
		start: make(chan struct{}),
		done:  make(chan struct{}),
	}
	b.append(firstReq)
	return b
}

func (b *batch2) append(o *batchedOperation) {
	b.ops[o.batchPriority] = append(b.ops[o.batchPriority], o)
	o.doneReturn <- b.done
}

func (b *batch2) Start() {
	close(b.start)
}

func (b *batch2) Done() <-chan struct{} {
	return b.done
}

// Build opens the batch for requests, and blocks until it becomes Running or is cancelled.
func (b *batch2) Build(ctx context.Context, inputs <-chan *batchedOperation) {
	for {
		select {
		case o := <-b.input:
			b.append(o)
		case <-ctx.Done():
			// TODO: error out non-master requests.
			return
		case <-b.start:
			// TODO: actually execute this.
			return
		}
	}
}

type batcher2 struct {
	kill chan struct{}

	batches chan *batch2

	requests chan *batchedOperation
}

func NewBatcher() *batcher2 {
	return &batcher2{
		batches: make(chan *batch2),
		requests: make(chan *batchedOperation),
		kill: make(chan struct{}),
	}
}

func (b *batcher2) Start() {
	go b.createBatches()
	go b.startBatches()
}

// createBatches creates new batches indefinitely, as needed.
func (b *batcher2) createBatches() {
	for {
		select {
		case <-b.kill:
			return
		case r := <-b.requests:
			nb := newB2(r)
			go nb.Build(r.ctx, b.requests)
			// This blocks until nb stops building and becomes the currently
			// running batch.
			b.batches <- nb
		}
	}
}

// startBatches starts batches and awaits their completion, indefinitely.
func (b *batcher2) startBatches() {
	for {
		select {
		case <-b.kill:
			return
		case toStart := <-b.batches:
			toStart.Start()
			<-toStart.Done()
		}
	}
}

// AssignTasks runs the given request within a batch of other concurrent requests.
//
// Threadsafe.
func (b *batcher2) AssignTasks(ctx context.Context, r *swarming.AssignTasksRequest) (*swarming.AssignTasksResponse, error) {
	op, result := operations.AssignTasks(r)
	dc := make(chan (<-chan struct{}))
	bo := &batchedOperation{
		ctx: ctx,
		batchPriority: priorityAssign,
		doneReturn: dc,
		op: op,
		resp: result,
	}
	b.requests <- bo
	done := <- dc
	select {
	case <-ctx.Done():
			// handle:
	case <-done:
			// handle:
	}
}