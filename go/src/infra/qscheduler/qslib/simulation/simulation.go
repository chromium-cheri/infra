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

// Package simulation implements a simulation engine for the quota scheduler,
// which allows one to experiment with the scheduling algorithm under various
// workloads and account configurations.
package simulation

import (
	"fmt"
	"time"

	"github.com/golang/protobuf/ptypes/duration"
	"github.com/golang/protobuf/ptypes/timestamp"

	"infra/qscheduler/qslib/mutaters"
	"infra/qscheduler/qslib/scheduler"
	"infra/qscheduler/qslib/types"
	"infra/qscheduler/qslib/types/task"
	"infra/qscheduler/qslib/types/vector"
)

// NewSimulation creates a new simulation state given a simulation config and
// starting time.
func NewSimulation(c *Config, t0 time.Time) *State {
	s := types.NewState()
	for i := int32(0); i < c.NumWorkers; i++ {
		id := fmt.Sprintf("wk%d", i)
		s.Workers[id] = &types.Worker{Labels: []string{}}
	}

	for a := range c.QsConfig.AccountConfigs {
		s.Balances[a] = vector.New()
	}

	gens := make([]*Generator, len(c.Workloads))
	for i, w := range c.Workloads {
		gens[i] = NewGenerator(t0, w)
	}
	s.LastAccountUpdate = tsTs(t0)

	return &State{
		Generators:        gens,
		QsState:           s,
		RequestDurations:  make(map[string]*duration.Duration),
		WorkerFinishTimes: make(map[string]*timestamp.Timestamp),
		Time:              tsTs(t0),
	}
}

// RunSimulation runs a simulation state forward by nSteps time steps, separated
// by a given step duration.
func RunSimulation(state *State, config *Config, step time.Duration, nSteps int) {
	t0 := tT(state.Time)
	for i := 0; i < nSteps; i++ {
		t := tT(state.Time)
		t = t.Add(step)
		state.Time = tsTs(t)
		if i%1000 == 0 {
			fmt.Printf("Tick #%d at simulation time %+v\n", i, t.Sub(t0))
		}
		// Run through workload generators.
		for j, g := range state.Generators {
			w := config.Workloads[j]
			gens := g.advanceTo(t, w)
			for _, gen := range gens {
				fmt.Printf("Adding request %s\n", gen.Id)
				dur := gen.Duration
				state.QsState.Requests[gen.Id] = gen.Request
				state.RequestDurations[gen.Id] = dD(dur)
			}
		}

		if err := scheduler.UpdateAccounts(state.QsState, config.QsConfig, t); err != nil {
			panic(err)
		}

		// Run through workers and finish completed jobs.
		for wid, endTime := range state.WorkerFinishTimes {
			end := tT(endTime)
			if !end.After(t) {
				run := state.QsState.Workers[wid].RunningTask
				fmt.Printf("Completed req %s on worker %s\n", run.Request, wid)
				state.QsState.Workers[wid].RunningTask = nil
				delete(state.WorkerFinishTimes, wid)
				delete(state.RequestDurations, run.RequestId)
				// TODO: record some kind of statistics about the completed job.
			}
		}

		// Run through scheduler.
		muts := scheduler.QuotaSchedule(state.QsState, config.QsConfig)
		for _, m := range muts {
			fmt.Println(m.Explain())
			switch m.(type) {
			case *mutaters.AssignIdleWorker:
				x := m.(*mutaters.AssignIdleWorker)
				startTask(state, config, t, x.RequestId, x.WorkerId)
			case *mutaters.PreemptTask:
				x := m.(*mutaters.PreemptTask)
				startTask(state, config, t, x.RequestId, x.WorkerId)
			}
		}

		// Cancel too-old requests.
		for rid, req := range state.QsState.Requests {
			if tD(config.ExpirationTime) > t.Sub(tT(req.EnqueueTime)) {
				fmt.Printf("Cancelled req %s due to timeout.\n", rid)
				delete(state.QsState.Requests, rid)
			}
		}
	}
}

// startTask starts a task on a worker within a simulation, and computes and records the
// time at which that task should finish.
func startTask(state *State, config *Config, t time.Time, reqId string, workerId string) {
	dur, ok := state.RequestDurations[reqId]
	if !ok {
		panic(fmt.Sprintf("No duration known for request id %s", reqId))
	}
	finishTime := t.Add(tD(dur))

	w, ok := state.QsState.Workers[workerId]
	if !ok {
		panic(fmt.Sprintf("No worker known for worker id %s", workerId))
	}

	req := w.RunningTask.Request

	// TODO: Consider whether this should actually be a task-labels-are-subset-
	// of-worker check, instead of set equality.
	if !task.LabelSet(w.Labels).Equal(task.LabelSet(req.Labels)) {
		finishTime = finishTime.Add(tD(config.ProvisioningTime))
	}

	state.WorkerFinishTimes[workerId] = tsTs(finishTime)
}
