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
	"reflect"
	"testing"
	"strconv"
	"time"

	"infra/qscheduler/qslib/mutaters"
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/account"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"

	"github.com/golang/protobuf/ptypes"
)

func assertMutations(t *testing.T, expects []mutaters.Mutater, actual []mutaters.Mutater) {
	for i, mut := range actual {
		expect := expects[0]
		expects = expects[1:]
		if !reflect.DeepEqual(mut, expect) {
			t.Errorf("At element %d got: %+v, want: %+v", i, mut, expect)
		}
	}
	if len(expects) != 0 {
		t.Errorf("Got %d fewer than expected muts", len(expects))
	}
}

func TestMatchWithIdleWorkers(t *testing.T) {
	t.Parallel()
	state := types.State{
		Workers: map[string]*types.Worker{
			"w0": &types.Worker{Id: "w0"},
			"w1": &types.Worker{Id: "w1", Labels: []string{"label1"}},
		},
		Requests: map[string]*task.Request{
			"t1": &task.Request{Id: "t1", AccountId: "a1", Labels: []string{"label1"}},
			"t2": &task.Request{Id: "t2", AccountId: "a1", Labels: []string{"label2"}},
		},
		Balances: map[string]*vector.Vector{
			"a1": vector.New(2, 0, 0),
		},
	}

	config := types.Config{
		AccountConfigs: map[string]*account.Config{
			"a1": account.NewConfig(),
		},
	}

	expects := []mutaters.Mutater{
		&mutaters.AssignIdleWorker{Priority: 0, RequestId: "t1", WorkerId: "w1"},
		&mutaters.AssignIdleWorker{Priority: 0, RequestId: "t2", WorkerId: "w0"},
	}

	muts := QuotaSchedule(&state, &config)
	assertMutations(t, expects, muts)
}

func TestReprioritize(t *testing.T) {
	t.Parallel()
	// Prepare a situation in which one P0 job (out of 2 running) will be
	// demoted, and a separate P2 job will be promoted to P1.
	config := types.Config{
		AccountConfigs: map[string]*account.Config{
			"a1": &account.Config{ChargeRate: vector.New(1.5, 1.5)},
		},
	}
	state := types.State{
		Balances: map[string]*vector.Vector{
			"a1": vector.New(2*account.DemoteThreshold, 2*account.PromoteThreshold, 0),
		},
		Workers: map[string]*types.Worker{
			"w1": &types.Worker{Id: "w1",
				RunningTask: &task.Run{
					Cost:     vector.New(1),
					Priority: 0,
					Request:  &task.Request{Id: "t1", AccountId: "a1"},
				},
			},
			"w2": &types.Worker{
				Id: "w2",
				RunningTask: &task.Run{
					Priority: 0,
					Request:  &task.Request{Id: "t2", AccountId: "a1"},
					Cost:     vector.New(),
				},
			},
			"w3": &types.Worker{
				Id: "w3",
				RunningTask: &task.Run{
					Cost:     vector.New(1),
					Priority: 2,
					Request:  &task.Request{Id: "t3", AccountId: "a1"},
				},
			},
			"w4": &types.Worker{
				Id: "w4",
				RunningTask: &task.Run{
					Priority: 2,
					Request:  &task.Request{Id: "t4", AccountId: "a1"},
					Cost:     vector.New(),
				},
			},
		},
	}

	expects := []mutaters.Mutater{
		&mutaters.ChangePriority{NewPriority: 1, WorkerId: "w2"},
		&mutaters.ChangePriority{NewPriority: 1, WorkerId: "w3"},
	}

	muts := QuotaSchedule(&state, &config)
	assertMutations(t, expects, muts)
}

func TestPreempt(t *testing.T) {
	t.Parallel()
	config := types.Config{
		AccountConfigs: map[string]*account.Config{
			"a1": account.NewConfig(),
			"a2": account.NewConfig(),
		},
	}
	state := types.State{
		Balances: map[string]*vector.Vector{
			"a1": vector.New(),
			"a2": vector.New(1),
		},
		Requests: map[string]*task.Request{
			"t1": &task.Request{AccountId: "a2", Id: "t1"},
		},
		Workers: map[string]*types.Worker{
			"w1": &types.Worker{
				Id: "w1",
				RunningTask: &task.Run{
					Cost:     vector.New(.5, .5, .5),
					Priority: 1,
					Request:  &task.Request{Id: "t2", AccountId: "a1"},
				},
			},
		},
	}

	expects := []mutaters.Mutater{
		&mutaters.PreemptTask{Priority: 0, WorkerId: "w1", RequestId: "t1"},
	}

	muts := QuotaSchedule(&state, &config)
	assertMutations(t, expects, muts)
}

func TestUpdateErrors(t *testing.T) {
	cases := []struct {
		State  *types.State
		Config *types.Config
		T      time.Time
		Expect error
	}{
		{
			types.NewState(),
			types.NewConfig(),
			time.Unix(0, 0),
			errors.New("timestamp: nil Timestamp"),
		},
		{
			stateAtTime(time.Unix(100, 0).UTC()),
			types.NewConfig(),
			time.Unix(0, 0).UTC(),
			&UpdateOrderError{Next: time.Unix(0, 0).UTC(), Previous: time.Unix(100, 0).UTC()},
		},
		{
			stateAtTime(time.Unix(0, 0)),
			types.NewConfig(),
			time.Unix(1, 0),
			nil,
		},
	}

	for i, test := range cases {
		e := UpdateAccounts(test.State, test.Config, test.T)
		if !reflect.DeepEqual(e, test.Expect) {
			t.Errorf("In case %d, got error: %+v, want error: %+v", i, e, test.Expect)
		}
	}
}

func TestUpdate(t *testing.T) {
	cases := []struct {
		Running []struct {
			Id			 string
			Account  string
			Priority int32
		}
		Configs  map[string]*account.Config
		Balances map[string]*vector.Vector
		Time time.Time
		ExpectBalances   map[string]*vector.Vector
		ExpectCosts [string]*vector.Vector
	}{
		{},
	}
	for i, test := range cases {
		s := stateAtTime(time.Unix(0, 0))
		for j, r := range test.Running {
			req := &task.Request{AccountId: r.Account, r.Id}
			run := &task.Run{Cost: vector.New(), Priority: r.Priority, Request: req}
			s.Workers[strconv.Itoa(j)] = &types.Worker{RunningTask: run}
		}
		s.Balances = test.Balances
		c := types.NewConfig()
		c.AccountConfigs = test.Configs

		err := UpdateAccounts(s, c, test.Time)
		if err != nil {
			t.Errorf("In case %d got error %+v, expected nil", i, err)
		}

		if !reflect.DeepEqual(test.ExpectBalances, s.Balances) {
			t.Errorf("In case %d got balances %+v, want %+v", i, s.Balances, test.ExpectBalances)
		}

		for rid, cost := range test.ExpectCosts {
			if !reflect.DeepEqual(cost, )
		}
	}
}

func stateAtTime(t time.Time) *types.State {
	s := types.NewState()
	ts, err := ptypes.TimestampProto(t)
	if err != nil {
		panic(err)
	}
	s.LastAccountUpdate = ts
	return s
}
