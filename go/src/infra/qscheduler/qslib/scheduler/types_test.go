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

// TODO(akeshet): The tests in this file make use of a lot of unexported
// methods and fields. It would be better if they were rewritten to use
// only the exported API of the scheduler. That would also entail building
// an exported API for getting job prioritization.

package scheduler

import (
	"context"
	"sort"
	"testing"
	"time"

	"infra/qscheduler/qslib/protos/metrics"

	"github.com/google/go-cmp/cmp"
	"github.com/kylelemons/godebug/pretty"
	. "github.com/smartystreets/goconvey/convey"

	"go.chromium.org/luci/common/data/stringset"
)

func TestClone(t *testing.T) {
	Convey("Given a state with some balances, accounts, and requests", t, func() {
		ctx := context.Background()
		tm := time.Unix(100, 0).UTC()
		s := New(tm)
		s.AddAccount(ctx, "aid", NewAccountConfig(1, 1, []float32{2, 3, 4}, false, ""), []float32{1, 2, 3, 4, 5})
		s.AddRequest(ctx, NewTaskRequest("req1", "a1", stringset.NewFromSlice("provision 1", "provision 2"), stringset.NewFromSlice("base 2", "base 1"), tm), tm, nil, NullEventSink)
		s.AddRequest(ctx, NewTaskRequest("req2", "a1", stringset.NewFromSlice("provision 3", "provision 4"), stringset.NewFromSlice("base 4", "base 3"), tm), tm, nil, NullEventSink)
		s.MarkIdle(ctx, "worker 1", stringset.NewFromSlice("base 1", "base 2"), tm, NullEventSink)
		s.MarkIdle(ctx, "worker 2", stringset.NewFromSlice("base foo", "base bar"), tm, NullEventSink)
		s.RunOnce(ctx, NullEventSink)

		Convey("test the state is transformed to metrics.SchedulerState.", func() {
			accounts := []*metrics.SchedulerState_Account{
				{
					Id:      "aid",
					Balance: []float32{1, 2, 3, 4, 5},
				},
			}

			queuedTasks := []*metrics.SchedulerState_Task{
				{
					Id:                  "req2",
					AccountId:           "a1",
					BaseLabels:          []string{"base 3", "base 4"},
					ProvisionableLabels: []string{"provision 3", "provision 4"},
				},
			}

			runningTasks := []*metrics.SchedulerState_Task{
				{
					Id:                  "req1",
					AccountId:           "a1",
					BaseLabels:          []string{"base 1", "base 2"},
					ProvisionableLabels: []string{"provision 1", "provision 2"},
				},
			}

			idleWorkers := []*metrics.SchedulerState_Worker{
				{
					Id:     "worker 2",
					TaskId: "",
					Labels: []string{"base bar", "base foo"},
				},
			}

			runningWorkers := []*metrics.SchedulerState_Worker{
				{
					Id:     "worker 1",
					TaskId: "req1",
					Labels: []string{"base 1", "base 2"},
				},
			}

			want := &metrics.SchedulerState{
				QueuedTasks:    queuedTasks,
				RunningTasks:   runningTasks,
				IdleWorkers:    idleWorkers,
				RunningWorkers: runningWorkers,
				Accounts:       accounts,
			}
			got := s.state.ToMetricsSchedulerState()
			sortLabels(got)
			diff := cmp.Diff(got, want)
			So(diff, ShouldBeBlank)
		})

		Convey("when state is Cloned via proto roundtrip, it should resemble itself.", func() {
			sClone := s.state.Clone()

			// Null out memoization fields.
			for _, t := range s.state.queuedRequests {
				t.memoizedFanoutGroup = 0
				t.fanoutGroupIsMemoized = false
			}
			for _, w := range s.state.workers {
				if !w.IsIdle() {
					w.runningTask.request.memoizedFanoutGroup = 0
					w.runningTask.request.fanoutGroupIsMemoized = false
				}
			}

			diff := pretty.Compare(s.state, sClone)
			So(diff, ShouldBeBlank)
		})
	})
}

// Set an order for the labels in tasks and workers. This prevents the unit test
// from being flaky.
func sortLabels(m *metrics.SchedulerState) {
	for _, worker := range m.RunningWorkers {
		sort.Strings(worker.Labels)
	}
	for _, worker := range m.IdleWorkers {
		sort.Strings(worker.Labels)
	}
	for _, task := range m.RunningTasks {
		sort.Strings(task.ProvisionableLabels)
		sort.Strings(task.BaseLabels)
	}
	for _, task := range m.QueuedTasks {
		sort.Strings(task.ProvisionableLabels)
		sort.Strings(task.BaseLabels)
	}
}
