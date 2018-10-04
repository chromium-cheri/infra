// Copyright 2018 The LUCI Authors.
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

package reconciler

import (
	"fmt"
	"testing"
	"time"

	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/tutils"

	"github.com/kylelemons/godebug/pretty"
)

// TestQuotaschedulerInterface ensures that scheduler.Scheduler is a valid
// implementation of the Scheduler interface.
func TestQuotaschedulerInterface(t *testing.T) {
	var s interface{} = &scheduler.Scheduler{}
	if _, ok := s.(Scheduler); !ok {
		t.Errorf("Scheduler interface should be implemented by *scheduler.Scheduler")
	}
}

func assertMatches(t *testing.T, description string,
	got []Match, want []Match) {
	t.Helper()
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(fmt.Sprintf("%s got unexpected matches diff (-got +want): %s", description, diff))
	}
}

// TestOneAssignment tests that a scheduler assignment for a single idle
// worker is correctly assigned, and that subsequent calls prior to
// ACK return the same assignment until it is ACKed.
func TestOneAssignment(t *testing.T) {
	fs := newFakeScheduler()
	state := New()
	const req = "r1"
	const worker = "w1"

	epoch := time.Unix(0, 0)
	ti := epoch
	fs.fakeSchedule(&scheduler.Assignment{
		RequestId: req,
		WorkerId:  worker,
		Type:      scheduler.Assignment_IDLE_WORKER,
		Time:      tutils.TimestampProto(ti),
	})

	idleWorkers := []*IdleWorker{
		&IdleWorker{worker, []string{}},
	}

	// Assign once for worker "w1".
	got := state.AssignTasks(fs, idleWorkers, ti)
	want := []Match{Match{worker, req}}
	assertMatches(t, "Simple single-worker assignment call", got, want)

	// Subsequent AssignTasks should return the same assignment, as it has not been
	// ACKed.
	ti = ti.Add(1)
	got = state.AssignTasks(fs, idleWorkers, ti)
	assertMatches(t, "Second assignment call", got, want)

	// Once the request is ACKed, it should stop being returned by AssignTasks.
	update := &TaskUpdate{
		Type:      TaskUpdate_ASSIGNED,
		RequestId: req,
		WorkerId:  worker,
		Time:      tutils.TimestampProto(epoch),
	}
	state.Notify(fs, update)
	got = state.AssignTasks(fs, idleWorkers, ti)
	assertMatches(t, "Post-ACK assignment call", got, []Match{})
}

// TestOneCancellation tests that a scheduler assignment to cancel a job
// is returned by Cancellations until ACKed, and that the preempting job
// is later assigned to the worker.
func TestOneCancellation(t *testing.T) {
	fs := newFakeScheduler()
	state := New()
	const oldReq = "r1"
	const newReq = "r2"
	const worker = "w1"
	otherWorker := &IdleWorker{
		ID:                  "w2",
		ProvisionableLabels: []string{},
	}

	epoch := time.Unix(0, 0)
	ti := epoch
	fs.fakeSchedule(&scheduler.Assignment{
		RequestId:   newReq,
		TaskToAbort: oldReq,
		Time:        tutils.TimestampProto(ti),
		Type:        scheduler.Assignment_PREEMPT_WORKER,
		WorkerId:    worker,
	})

	// Run an iteration of the scheduler, but fetching assignments for a different
	// worker.
	got := state.AssignTasks(fs, []*IdleWorker{otherWorker}, ti)
	assertMatches(t, "Other worker assignment", got, []Match{})

	// As a result of that scheduler iteration, we should now have a cancellation
	// pending.
	got = state.Cancellations()
	want := []Match{Match{oldReq, worker}}
	assertMatches(t, "Initial Cancellations call", got, want)

	// Cancellation should stay pending if it is not yet ACKed, across several
	// scheduler iterations.
	got = state.Cancellations()
	assertMatches(t, "Second Cancellations call", got, want)

	ti = ti.Add(1)
	state.AssignTasks(fs, []*IdleWorker{otherWorker}, ti)
	got = state.Cancellations()
	assertMatches(t, "Third Cancellations call", got, want)

	// Once ACKed cancellation should no longer be pending.
	ti = ti.Add(1)
	update := &TaskUpdate{
		Type:      TaskUpdate_INTERRUPTED,
		RequestId: oldReq,
		WorkerId:  worker,
		Time:      tutils.TimestampProto(ti),
	}
	state.Notify(fs, update)
	got = state.Cancellations()
	assertMatches(t, "Post-ACK Cancellations call", got, []Match{})

	// The new request should be assigned to the worker once it is idle.
	got = state.AssignTasks(fs, []*IdleWorker{&IdleWorker{worker, []string{}}}, ti)
	want = []Match{Match{worker, newReq}}
	assertMatches(t, "Post-ACK assignment call", got, want)
}

// TestQueuedAssignment tests that a scheduler assignment is queued until
// the relevant worker becomes idle, even if that worker was previously given
// its assignment by the scheduler.
func TestQueuedAssignment(t *testing.T) {
	fakeSch := newFakeScheduler()
	state := New()

	epoch := time.Unix(0, 0)
	ti := epoch

	w1 := []*IdleWorker{
		&IdleWorker{"w1", []string{}},
	}
	w2 := []*IdleWorker{
		&IdleWorker{"w2", []string{}},
	}

	// Mark w1 as idle, prior to any assignment for it.
	got := state.AssignTasks(fakeSch, w1, ti)
	assertMatches(t, "Pre-assignment call", got, []Match{})

	// Give an assignment to w1, but make call for w2.
	ti = ti.Add(1)
	fakeSch.fakeSchedule(&scheduler.Assignment{
		RequestId: "r1",
		WorkerId:  "w1",
		Type:      scheduler.Assignment_IDLE_WORKER,
		Time:      tutils.TimestampProto(ti),
	})
	got = state.AssignTasks(fakeSch, w2, ti)
	assertMatches(t, "Post-assignment call for w2", got, []Match{})

	// Assign for w1.
	ti = ti.Add(1)
	got = state.AssignTasks(fakeSch, w1, ti)
	want := []Match{Match{"w1", "r1"}}
	assertMatches(t, "Post-assignment call for w1", got, want)
}

// TestNotifyNewTask ensures that Notify for a NEW task results in that task
// being enqueued, and later scheduled.
func TestNotifyNewTask(t *testing.T) {
	r := New()
	s := &fifoScheduler{}

	r.Notify(s, &TaskUpdate{
		Type:      TaskUpdate_NEW,
		RequestId: "r1",
	})

	epoch := time.Unix(0, 0)
	got := r.AssignTasks(s, []*IdleWorker{&IdleWorker{ID: "w1"}}, epoch)
	want := []Match{Match{"w1", "r1"}}
	assertMatches(t, "New task", got, want)
}
