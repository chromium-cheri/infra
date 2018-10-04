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
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"infra/qscheduler/qslib/tutils"
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"

	"github.com/kylelemons/godebug/pretty"
)

// TestMatchWithIdleWorkers tests that the scheduler correctly matches
// requests with idle workers, if they are available.
func TestMatchWithIdleWorkers(t *testing.T) {
	t.Parallel()
	s := &Scheduler{
		&State{
			Workers: map[string]*Worker{
				"w0": NewWorker(),
				"w1": &Worker{Labels: []string{"label1"}},
			},
			QueuedRequests: map[string]*task.Request{
				"t1": &task.Request{AccountId: "a1", Labels: []string{"label1"}},
				"t2": &task.Request{AccountId: "a1", Labels: []string{"label2"}},
			},
			Balances: map[string]*vector.Vector{
				"a1": vector.New(2, 0, 0),
			},
		},
		&Config{
			AccountConfigs: map[string]*account.Config{
				"a1": account.NewConfig(),
			},
		},
	}

	expects := []*Assignment{
		&Assignment{Type: Assignment_IDLE_WORKER, Priority: 0, RequestId: "t1", WorkerId: "w1"},
		&Assignment{Type: Assignment_IDLE_WORKER, Priority: 0, RequestId: "t2", WorkerId: "w0"},
	}

	muts := s.RunOnce()

	if diff := pretty.Compare(muts, expects); diff != "" {
		t.Errorf(fmt.Sprintf("Unexpected mutations diff (-got +want): %s", diff))
	}
}

// TestReprioritize tests that the scheduler correctly changes the priority
// of running jobs (promote or demote) if the account balance makes that
// necessary.
func TestSchedulerReprioritize(t *testing.T) {
	t.Parallel()
	// Prepare a situation in which one P0 job (out of 2 running) will be
	// demoted, and a separate P2 job will be promoted to P1.
	s := &Scheduler{
		&State{
			Balances: map[string]*vector.Vector{
				"a1": vector.New(2*account.DemoteThreshold, 2*account.PromoteThreshold, 0),
			},
			Workers: map[string]*Worker{
				"w1": &Worker{
					RunningTask: &task.Run{
						Cost:      vector.New(1),
						Priority:  0,
						Request:   &task.Request{AccountId: "a1"},
						RequestId: "r1",
					},
				},
				"w2": &Worker{
					RunningTask: &task.Run{
						Priority:  0,
						Request:   &task.Request{AccountId: "a1"},
						Cost:      vector.New(),
						RequestId: "r2",
					},
				},
				"w3": &Worker{
					RunningTask: &task.Run{
						Cost:      vector.New(1),
						Priority:  2,
						Request:   &task.Request{AccountId: "a1"},
						RequestId: "r3",
					},
				},
				"w4": &Worker{
					RunningTask: &task.Run{
						Priority:  2,
						Request:   &task.Request{AccountId: "a1"},
						Cost:      vector.New(),
						RequestId: "r4",
					},
				},
			},
		},
		&Config{
			AccountConfigs: map[string]*account.Config{
				"a1": &account.Config{ChargeRate: vector.New(1.5, 1.5)},
			},
		},
	}

	expects := s.state.Clone()
	expects.Workers["w2"].RunningTask.Priority = 1
	expects.Workers["w3"].RunningTask.Priority = 1
	expects.regenCache()

	muts := s.RunOnce()

	if len(muts) != 0 {
		t.Errorf("Unexpected muts, got %s want {}", muts)
	}

	assertStateEqual(t, "reprioritize", s.state, expects)
}

// TestPreempt tests that the scheduler correctly preempts lower priority jobs
// running on a worker, when a higher priority job appears to take its place.
func TestSchedulerPreempt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		S      *Scheduler
		Expect []*Assignment
	}{
		// Case 0
		//
		// Basic preemption of a job by a higher priority job.
		{
			&Scheduler{
				&State{
					Balances: map[string]*vector.Vector{
						"a1": vector.New(),
						"a2": vector.New(1),
					},
					QueuedRequests: map[string]*task.Request{
						"t1": &task.Request{AccountId: "a2"},
					},
					Workers: map[string]*Worker{
						"w1": &Worker{
							RunningTask: &task.Run{
								Cost:      vector.New(.5, .5, .5),
								Priority:  1,
								Request:   &task.Request{AccountId: "a1"},
								RequestId: "t2",
							},
						},
					},
				},
				&Config{
					AccountConfigs: map[string]*account.Config{
						"a1": account.NewConfig(),
						"a2": account.NewConfig(),
					},
				},
			},
			[]*Assignment{
				&Assignment{Type: Assignment_PREEMPT_WORKER, Priority: 0, WorkerId: "w1", RequestId: "t1", TaskToAbort: "t2"},
			},
		},
		// Case 1
		//
		// Preemption will be skipped if:
		// - the preempting account has insufficient funds.
		// - the preempting account already has lower priority jobs.
		{
			&Scheduler{
				&State{
					// Both accounts a1 and a2 have P0 quota.
					Balances: map[string]*vector.Vector{
						// a1 has insufficient balance to preempt jobs.
						"a1": vector.New(0.1 * account.PromoteThreshold),
						// a2 would have sufficient balance to preempt jobs, but has
						// insufficient balance to promote its already running job, and
						// thus is banned from preempting jobs.
						"a2": vector.New(0.9 * account.PromoteThreshold),
					},
					QueuedRequests: map[string]*task.Request{
						"t1": &task.Request{AccountId: "a1"},
						"t2": &task.Request{AccountId: "a2"},
					},
					Workers: map[string]*Worker{
						// A job is running, but it is too costly for a1 to preempt.
						"w1": &Worker{
							RunningTask: &task.Run{
								Cost:      vector.New(0.5*account.PromoteThreshold, 0, 0),
								Priority:  1,
								Request:   &task.Request{},
								RequestId: "other_req",
							},
						},
						// A job is running for a2 at a lower priority, so a2 is banned
						// from preempting jobs.
						"w2": &Worker{
							RunningTask: &task.Run{
								Cost:      vector.New(0.5 * account.PromoteThreshold),
								Priority:  1,
								Request:   &task.Request{AccountId: "a2"},
								RequestId: "t3",
							},
						},
					},
				},
				&Config{
					AccountConfigs: map[string]*account.Config{
						"a1": &account.Config{ChargeRate: vector.New(1)},
						"a2": &account.Config{ChargeRate: vector.New(1)},
					},
				},
			},
			// No preemptions or other mutations should result.
			[]*Assignment{},
		},
	}

	for i, test := range cases {
		actual := test.S.RunOnce()
		if diff := pretty.Compare(actual, test.Expect); diff != "" {
			t.Errorf(fmt.Sprintf("Case %d, unexpected mutations diff (-got +want): %s", i, diff))
		}
	}
}

// TestUpdateErrors test that UpdateBalance returns the correct errors
// under error conditions.
func TestUpdateErrors(t *testing.T) {
	cases := []struct {
		S      *Scheduler
		T      time.Time
		Expect error
	}{
		{
			&Scheduler{
				NewState(),
				NewConfig(),
			},
			time.Unix(0, 0),
			errors.New("timestamp: nil Timestamp"),
		},
		{
			&Scheduler{
				stateAtTime(time.Unix(100, 0).UTC()),
				NewConfig(),
			},
			time.Unix(0, 0).UTC(),
			&UpdateOrderError{Next: time.Unix(0, 0).UTC(), Previous: time.Unix(100, 0).UTC()},
		},
		{
			&Scheduler{
				stateAtTime(time.Unix(0, 0)),
				NewConfig(),
			},
			time.Unix(1, 0),
			nil,
		},
	}

	for i, test := range cases {
		e := test.S.UpdateTime(test.T)
		if !reflect.DeepEqual(e, test.Expect) {
			t.Errorf("In case %d, got error: %+v, want error: %+v", i, e, test.Expect)
		}
	}
}

// TestUpdateBalance tests that UpdateBalance makes the correct modifications
// to account balances and task run costs.
func TestUpdateBalance(t *testing.T) {
	t0 := tutils.TimestampProto(epoch)
	t1 := tutils.TimestampProto(epoch.Add(1 * time.Second))
	t2 := tutils.TimestampProto(epoch.Add(2 * time.Second))

	cases := []struct {
		State  *State
		Config *Config
		T      time.Time
		Expect *State
	}{
		// Case 0:
		// Balances with no account config should be removed ("a1"). New balances
		// should be created if necessary and incremented appropriately ("a2").
		{
			&State{
				Balances:       map[string]*vector.Vector{"a1": vector.New()},
				LastUpdateTime: t0,
			},
			&Config{
				AccountConfigs: map[string]*account.Config{
					"a2": &account.Config{ChargeRate: vector.New(1), MaxChargeSeconds: 2},
				},
			},
			epoch.Add(1 * time.Second),
			&State{
				Balances:       map[string]*vector.Vector{"a2": vector.New(1)},
				LastUpdateTime: t1,
			},
		},
		// Case 1:
		// Running jobs should count against the account. Cost of a running job
		// should be initialized if necessary, and incremented.
		//
		// Charges should be proportional to time advanced (2 seconds in this case).
		{
			&State{
				Balances: map[string]*vector.Vector{"a1": vector.New()},
				Workers: map[string]*Worker{
					// Worker running a task.
					"w1": &Worker{
						RunningTask: &task.Run{
							Cost:     vector.New(1),
							Priority: 1,
							Request:  &task.Request{AccountId: "a1"},
						},
					},
					// Worker running a task with uninitialized Cost.
					"w2": &Worker{
						RunningTask: &task.Run{
							Priority: 2,
							Request:  &task.Request{AccountId: "a1"},
						},
					},
					// Worker running a task with invalid account.
					"w3": &Worker{
						RunningTask: &task.Run{
							Priority: account.FreeBucket,
							Request:  &task.Request{AccountId: "a2"},
						},
					},
				},
				LastUpdateTime: t0,
			},
			&Config{
				AccountConfigs: map[string]*account.Config{
					"a1": &account.Config{ChargeRate: vector.New(1), MaxChargeSeconds: 1},
				},
			},
			epoch.Add(2 * time.Second),
			&State{
				Balances:       map[string]*vector.Vector{"a1": vector.New(1, -2, -2)},
				LastUpdateTime: t2,
				Workers: map[string]*Worker{
					"w1": &Worker{
						RunningTask: &task.Run{
							Cost:     vector.New(1, 2),
							Priority: 1,
							Request:  &task.Request{AccountId: "a1"},
						},
					},
					"w2": &Worker{
						RunningTask: &task.Run{
							Cost:     vector.New(0, 0, 2),
							Priority: 2,
							Request:  &task.Request{AccountId: "a1"},
						},
					},
					"w3": &Worker{
						RunningTask: &task.Run{
							Cost:     vector.New(),
							Priority: account.FreeBucket,
							Request:  &task.Request{AccountId: "a2"},
						},
					},
				},
			},
		},
	}

	for i, test := range cases {
		actual := test.State
		(&Scheduler{test.State, test.Config}).UpdateTime(test.T)
		if diff := pretty.Compare(actual, test.Expect); diff != "" {
			t.Errorf(fmt.Sprintf("Case %d unexpected mutations diff (-got +want): %s", i, diff))
		}
	}
}

// TestAddRequest ensures that AddRequest enqueues a request.
func TestAddRequest(t *testing.T) {
	tm := time.Unix(0, 0)
	s := New()
	r := &task.Request{}
	s.AddRequest("r1", r, tm)
	if s.state.QueuedRequests["r1"] != r {
		t.Errorf("AddRequest did not enqueue request.")
	}
}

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
			"w1": &Worker{Labels: []string{"lab1"}, ConfirmedTime: tutils.TimestampProto(tm)}},
	}
	assertStateEqual(t, "new idle worker", state, want)

	// Forward in time update should be respected.
	tm2 := tm.Add(1)
	state.markIdle("w1", []string{"lab2"}, tm2)
	want = &State{
		Workers: map[string]*Worker{
			"w1": &Worker{Labels: []string{"lab2"}, ConfirmedTime: tutils.TimestampProto(tm2)}},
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
				ConfirmedTime: tutils.TimestampProto(tm1),
				RunningTask:   &task.Run{RequestId: "r1", Request: &task.Request{}},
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
			"w1": &Worker{Labels: []string{"lab1"}, ConfirmedTime: tutils.TimestampProto(tm2)}},
	}
	assertStateEqual(t, "forward update to running worker", state, want)
}

// TestNotify tests that the Notify method behaves as expected.
func TestNotify(t *testing.T) {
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
	state.notify("w1", "", tm0)
	assertStateEqual(t, "ignored idle worker update", state, want)
	state.notify("", "r1", tm0)
	assertStateEqual(t, "ignored idle request update", state, want)
	state.notify("w2", "r1", tm0)
	assertStateEqual(t, "ignored wrong worker update", state, want)
	state.notify("w1", "r2", tm0)
	assertStateEqual(t, "ignored wrong request update", state, want)

	// Forward in time updates should be respected.

	// Notification of already known match, should only update timestamps.
	state = backup.Clone()
	want = state.Clone()
	tp2 := tutils.TimestampProto(tm2)
	want.Workers["w1"].RunningTask.Request.ConfirmedTime = tp2
	want.Workers["w1"].ConfirmedTime = tp2
	state.notify("w1", "r1", tm2)
	assertStateEqual(t, "forward update of known match", state, want)

	// Notification of wrong worker for request should delete both worker and request.
	state = backup.Clone()
	want = NewState()
	state.notify("w2", "r1", tm2)
	assertStateEqual(t, "forward update of wrong worker for request", state, want)

	// Notification of idle worker for request should be equivalent to state with
	// idle worker.
	state = backup.Clone()
	want = NewState()
	want.markIdle("w1", []string{}, tm2)
	state.notify("w1", "", tm2)
	assertStateEqual(t, "forward update of idle worker", state, want)

	// Notification of idle request should be equivalent to state with enqueued
	// request.
	state = backup.Clone()
	want = NewState()
	want.addRequest("r1", &task.Request{ConfirmedTime: tutils.TimestampProto(tm2)}, tm2)
	state.notify("", "r1", tm2)
	assertStateEqual(t, "forward update of idle request", state, want)

}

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
	got.regenCache()
	want.regenCache()
	if diff := pretty.Compare(got, want); diff != "" {
		t.Errorf(fmt.Sprintf("Case [%s] unexpected state diff (-got +want): %s", desc, diff))
	}
}
