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

package scheduler

import (
	"infra/qscheduler/qslib/protos/metrics"
	"infra/qscheduler/qslib/tutils"
	"sort"

	"github.com/golang/protobuf/ptypes/timestamp"
)

// Snapshot ...
type Snapshot struct {
	Accounts []*metrics.Account
	Tasks    []*metrics.Task
	Workers  []*metrics.Worker
}

// Transfer the state struct to metrics.SchedulerState proto.
func (s *state) toSnapshot(poolID string) *Snapshot {
	accounts := make([]*metrics.Account, 0, len(s.balances)+len(s.workers))
	for aid, bal := range s.balances {
		accounts = append(accounts, toMetricsAccount(
			aid,
			bal,
			poolID,
			tutils.TimestampProto(s.lastUpdateTime)))
	}

	tasks := make([]*metrics.Task, 0, len(s.queuedRequests))
	for _, rq := range s.queuedRequests {
		tasks = append(tasks, toMetricsTask(
			rq,
			"",
			poolID,
			tutils.TimestampProto(s.lastUpdateTime)))
	}

	workers := make([]*metrics.Worker, 0, len(s.workers))
	for _, sw := range s.workers {

		workers = append(workers, toMetricsWorker(
			sw,
			poolID,
			tutils.TimestampProto(s.lastUpdateTime),
		))
		if !sw.IsIdle() {
			tasks = append(tasks, toMetricsTask(
				sw.runningTask.request,
				string(sw.ID),
				poolID,
				tutils.TimestampProto(s.lastUpdateTime)))
		}
	}

	return &Snapshot{
		sortAccountByID(accounts),
		sortTaskByID(tasks),
		sortWorkerByID(workers),
	}
}

func toMetricsAccount(id AccountID, balance Balance, PoolID string, t *timestamp.Timestamp) *metrics.Account {
	bCopy := balance
	return &metrics.Account{
		Id:           &metrics.Account_ID{Name: string(id)},
		Pool:         &metrics.Pool{Id: PoolID},
		Balance:      bCopy[:],
		SnapshotTime: t,
	}
}

func toMetricsTask(rq *TaskRequest, w string, PoolID string, t *timestamp.Timestamp) *metrics.Task {
	return &metrics.Task{
		Id:                  &metrics.Task_ID{Name: string(rq.ID)},
		Pool:                &metrics.Pool{Id: string(PoolID)},
		AccountId:           &metrics.Account_ID{Name: string(rq.AccountID)},
		WorkerId:            &metrics.Worker_ID{Name: w},
		BaseLabels:          sortLabels(rq.BaseLabels),
		ProvisionableLabels: sortLabels(rq.ProvisionableLabels),
		SnapshotTime:        t,
	}
}

func toMetricsWorker(w *Worker, PoolID string, t *timestamp.Timestamp) *metrics.Worker {
	taskID := ""
	if !w.IsIdle() {
		taskID = string(w.runningTask.request.ID)
	}
	return &metrics.Worker{
		Id:           &metrics.Worker_ID{Name: string(w.ID)},
		Pool:         &metrics.Pool{Id: string(PoolID)},
		TaskId:       &metrics.Task_ID{Name: taskID},
		Labels:       sortLabels(w.Labels.ToSlice()),
		SnapshotTime: t,
	}
}

func sortAccountByID(accounts []*metrics.Account) []*metrics.Account {
	sort.Slice(accounts, func(i, j int) bool {
		return accounts[i].GetId().GetName() < accounts[j].GetId().GetName()
	})
	return accounts
}

func sortTaskByID(tasks []*metrics.Task) []*metrics.Task {
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].GetId().GetName() < tasks[j].GetId().GetName()
	})
	return tasks
}

func sortWorkerByID(workers []*metrics.Worker) []*metrics.Worker {
	sort.Slice(workers, func(i, j int) bool {
		return workers[i].GetId().GetName() < workers[j].GetId().GetName()
	})
	return workers
}

// A wrapper to sort labels.
func sortLabels(labels []string) []string {
	sort.Strings(labels)
	return labels
}
