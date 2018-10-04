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

package scheduler

import (
	"fmt"
	"testing"
	"time"

	"github.com/kylelemons/godebug/pretty"

	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

// TestMarkIdle tests that a new worker is marked idle by MarkIdle, and that
// a subsequent updates to it are only respected if their timestamp is newer
// that the previous one.
func TestMarkIdle(t *testing.T) {
	// Previously unknown worker should be marked as idle.
	tm := time.Unix(1, 1)
	state := NewState()
	state.markIdle("w1", []string{"lab1"}, tm)
	want := &State{
		Workers: map[string]*Worker{
			"w1": &Worker{Labels: []string{"lab1"}, ConfirmedIdleTime: tutils.TimestampProto(tm)}},
	}
	assertStateEqual(t, "new idle worker", state, want)

	// Forward in time update should be respected.
	tm2 := tm.Add(1)
	state.markIdle("w1", []string{"lab2"}, tm2)
	want = &State{
		Workers: map[string]*Worker{
			"w1": &Worker{Labels: []string{"lab2"}, ConfirmedIdleTime: tutils.TimestampProto(tm2)}},
	}
	assertStateEqual(t, "updated idle worker", state, want)

	// Backward in time update should be ignored.
	state.markIdle("w1", []string{"lab3"}, tm)
	assertStateEqual(t, "ignored update to idle worker", state, want)
}

// TestMarkRunningWorkerIdle tests that a previously running worker can be
// marked idle.
func TestMarkRunningWorkerIdle(t *testing.T) {
	tm0 := time.Unix(0, 0)
	tm1 := tm0.Add(1)
	tm2 := tm1.Add(1)

	state := &State{
		Workers: map[string]*Worker{
			"w1": &Worker{
				ConfirmedIdleTime: tutils.TimestampProto(tm1),
				RunningTask:       &task.Run{RequestId: "r1", Request: &task.Request{ConfirmedTime: tutils.TimestampProto(tm1)}},
			},
		},
	}
	state.regenCache()

	// Backward in time update should be ignored.
	want := state.Clone()
	state.markIdle("w1", []string{"lab1"}, tm0)
	assertStateEqual(t, "backward update to running worker", state, want)

	// Forward in time update should be respected.
	state.markIdle("w1", []string{"lab1"}, tm2)
	want = &State{
		Workers: map[string]*Worker{
			"w1": &Worker{Labels: []string{"lab1"}, ConfirmedIdleTime: tutils.TimestampProto(tm2)}},
	}
	assertStateEqual(t, "forward update to running worker", state, want)
}

// TestNotify tests that the Notify method behaves as expected.
/*func TestNotify(t *testing.T) {
	tm0 := time.Unix(0, 0)
	tm1 := tm0.Add(1)
	tm2 := tm1.Add(1)
	state := &State{
		Workers: map[string]*Worker{
			"w1": &Worker{
				ConfirmedTime: tutils.TimestampProto(tm1),
				RunningTask: &task.Run{
					RequestId: "r1",
					Request:   &task.Request{ConfirmedTime: tutils.TimestampProto(tm1)},
				},
			},
		},
	}
	state.regenCache()
	backup := state.Clone()

	// Backward in time updates should be ignored.
	want := state.Clone()
	state.notifyRequest("w1", "", tm0)
	assertStateEqual(t, "ignored idle worker update", state, want)
	state.notifyRequest("", "r1", tm0)
	assertStateEqual(t, "ignored idle request update", state, want)
	state.notifyRequest("w2", "r1", tm0)
	assertStateEqual(t, "ignored wrong worker update", state, want)
	state.notifyRequest("w1", "r2", tm0)
	assertStateEqual(t, "ignored wrong request update", state, want)

	// Forward in time updates should be respected.

	// Notification of already known match, should only update timestamps.
	state = backup.Clone()
	want = state.Clone()
	tp2 := tutils.TimestampProto(tm2)
	want.Workers["w1"].RunningTask.Request.ConfirmedTime = tp2
	want.Workers["w1"].ConfirmedTime = tp2
	state.notifyRequest("w1", "r1", tm2)
	assertStateEqual(t, "forward update of known match", state, want)

	// Notification of wrong worker for request should delete both worker and request.
	state = backup.Clone()
	want = NewState()
	state.notifyRequest("w2", "r1", tm2)
	assertStateEqual(t, "forward update of wrong worker for request", state, want)

	// Notification of idle worker for request should be equivalent to state with
	// idle worker.
	state = backup.Clone()
	want = NewState()
	want.markIdle("w1", []string{}, tm2)
	state.notifyRequest("w1", "", tm2)
	assertStateEqual(t, "forward update of idle worker", state, want)

	// Notification of idle request should be equivalent to state with enqueued
	// request.
	state = backup.Clone()
	want = NewState()
	want.addRequest("r1", &task.Request{ConfirmedTime: tutils.TimestampProto(tm2)}, tm2)
	state.notifyRequest("", "r1", tm2)
	assertStateEqual(t, "forward update of idle request", state, want)

}*/

// stateAtTime is a testing helper that creates an initialized but empty
//  State instance with the given time as its LastAccountUpdate time.
func stateAtTime(t time.Time) *State {
	s := NewState()
	s.LastUpdateTime = tutils.TimestampProto(t)
	return s
}

// Helper method to assert that two State instances are deeply equal.
func assertStateEqual(t *testing.T, desc string, got *State, want *State) {
	t.Helper()
	// TODO(akeshet): eliminate this call to got.regenCache() and update tests
	// accordingly, so that we can test that cache is updated correctly by
	// the various state mutations.
	got.regenCache()
	want.regenCache()
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(fmt.Sprintf("Case [%s] unexpected state diff (-got +want): %s", desc, diff))
	}
}

// TestApplyIdleAssignment tests that Apply for IDLE_WORKER behaves correctly.
func TestApplyIdleAssignment(t *testing.T) {
	t.Parallel()
	state := &State{
		QueuedRequests: map[string]*task.Request{"t1": &task.Request{}},
		Workers:        map[string]*Worker{"w1": NewWorker()},
	}

	expect := &State{
		QueuedRequests: map[string]*task.Request{},
		Workers: map[string]*Worker{
			"w1": &Worker{RunningTask: &task.Run{
				RequestId: "t1",
				Priority:  1,
				Request:   &task.Request{},
				Cost:      vector.New()}},
		},
		RunningRequestsCache: map[string]string{"t1": "w1"},
	}

	mut := &Assignment{Type: Assignment_IDLE_WORKER, Priority: 1, RequestId: "t1", WorkerId: "w1"}
	state.applyAssignment(mut)

	if diff := pretty.Compare(state, expect); diff != "" {
		t.Errorf(fmt.Sprintf("Unexpected state diff (-got +want): %s", diff))
	}
}

// TestApplyPreempt tests that Apply for PREEMPT_WORKER behaves correctly.
func TestApplyPreempt(t *testing.T) {
	t.Parallel()
	state := &State{
		Balances: map[string]*vector.Vector{
			"a1": vector.New(),
			"a2": vector.New(2),
		},
		QueuedRequests: map[string]*task.Request{
			"t2": &task.Request{AccountId: "a2"},
		},
		Workers: map[string]*Worker{
			"w1": &Worker{RunningTask: &task.Run{
				Cost:      vector.New(1),
				Priority:  2,
				Request:   &task.Request{AccountId: "a1"},
				RequestId: "t1",
			}},
		},
	}

	expect := &State{
		Balances: map[string]*vector.Vector{
			"a1": vector.New(1),
			"a2": vector.New(1),
		},
		QueuedRequests: map[string]*task.Request{
			"t1": &task.Request{AccountId: "a1"},
		},
		Workers: map[string]*Worker{
			"w1": &Worker{RunningTask: &task.Run{
				Cost:      vector.New(1),
				Priority:  1,
				Request:   &task.Request{AccountId: "a2"},
				RequestId: "t2",
			},
			}},
		RunningRequestsCache: map[string]string{"t2": "w1"},
	}

	mut := &Assignment{Type: Assignment_PREEMPT_WORKER, Priority: 1, RequestId: "t2", WorkerId: "w1", TaskToAbort: "t1"}
	state.applyAssignment(mut)

	if diff := pretty.Compare(state, expect); diff != "" {
		t.Errorf(fmt.Sprintf("Unexpected state diff (-got +want): %s", diff))
	}
}
