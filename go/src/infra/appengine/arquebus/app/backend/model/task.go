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

package model

import (
	"context"
	"fmt"
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/common/errors"
)

type logEntry struct {
	Timestamp time.Time
	Message   string
}

const (
	taskKind = "Task"
	// nSchedules is the number of Task entities should exist for upcoming
	// schedules for each Assigner.
	nSchedules = 2
)

// Task is a task object that performs issue update operations at the scheduled
// time.
type Task struct {
	_kind  string                `gae:"$kind,Task"`
	_extra datastore.PropertyMap `gae:"-,extra"`

	ID          int64          `gae:"$id"`
	AssignerKey *datastore.Key `gae:"$parent"`

	// Schedule is the time that the task has been scheduled to run for.
	Schedule time.Time
	// Started is the time the task started.
	//
	// The value on this field has no meaning if the task has not run yet.
	Started time.Time `gae:",noindex"`
	// Ended is the time the current task was completed.
	//
	// The value on this field has no meaning until the task has been
	// succeeded or failed.
	Ended time.Time `gae:",noindex"`

	Status TaskStatus

	// Logs are an optional list of log entries, each is printed in
	// a separate line in UI.
	Logs []logEntry `gae:",noindex"`
}

// WriteLogln appends a new line with a given message into the Task entity.
func (te *Task) WriteLogln(format string, args ...interface{}) {
	te.Logs = append(te.Logs, logEntry{
		Timestamp: time.Now(),
		Message:   fmt.Sprintf(format, args...),
	})
}

// GetTask returns the Task entity matching with the Assigner and Task ID.
func GetTask(c context.Context, aid string, tid int64) (*Assigner, *Task, error) {
	ae, err := GetAssigner(c, aid)
	if err != nil {
		return nil, nil, err
	}
	if ae == nil {
		return nil, nil, errors.Reason(
			"Assigner %s doesn't exist", aid).Err()
	}

	te := &Task{AssignerKey: GenAssignerKey(c, ae), ID: tid}
	if err := datastore.Get(c, te); err != nil {
		return nil, nil, err
	}

	return ae, te, nil
}

// GetTasks returns a given number of Task entities sorted by Schedule in
// descending order.
//
// TODO(crbug/849469): add pagination
func GetTasks(c context.Context, aid string, limit int32) (*Assigner, []*Task, error) {
	var tes []*Task
	ae, err := GetAssigner(c, aid)
	if err != nil {
		return nil, nil, err
	}

	if ae == nil {
		return nil, nil, errors.Reason(
			"Assigner %s doesn't exist", aid).Err()
	}

	parent := GenAssignerKey(c, ae)
	q := datastore.NewQuery(taskKind).Ancestor(parent).Order("-Schedule")
	q = q.Limit(limit)

	if err := datastore.GetAll(c, q, &tes); err != nil {
		return nil, nil, err
	}
	return ae, tes, nil
}

// CreateSchedules creates at most a given number of Task entities for
// upcoming schedules, if there aren't enough Task entities.
func CreateSchedules(c context.Context, aid string) ([]*Task, error) {
	var tes []*Task
	err := datastore.RunInTransaction(c, func(c context.Context) error {
		ae, err := GetAssigner(c, aid)
		if err != nil {
			return err
		}

		if ae.IsDrained {
			return nil
		}
		tes, err = createScheduledTasks(c, nSchedules, ae)
		return err
	}, &datastore.TransactionOptions{})

	if err != nil {
		return nil, err
	}
	return tes, nil
}

func createScheduledTasks(c context.Context, n int, ae *Assigner) ([]*Task, error) {
	var tes []*Task
	ak := GenAssignerKey(c, ae)
	q := datastore.NewQuery(taskKind).Ancestor(ak)
	q = q.Order("-Schedule").Limit(int32(n))
	if err := datastore.GetAll(c, q, &tes); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	// the lastest schedule that a Task was created for.
	lsch := now.Add(-ae.Interval / 2)
	if len(tes) > 0 && tes[0].Schedule.After(lsch) {
		lsch = tes[0].Schedule
	}

	// # of Task entities with upcoming schedules.
	nsch := 0
	for _, te := range tes {
		if te.Schedule.After(now) &&
			te.Status == TaskStatus_Scheduled {
			nsch = nsch + 1
		}
	}

	nCreate := n - nsch
	if nCreate < 0 {
		nCreate = 0
	}
	tesToCreate := make([]*Task, 0, nCreate)
	for i := 0; i < nCreate; i++ {
		lsch := lsch.Add(ae.Interval)
		tesToCreate = append(tesToCreate, &Task{
			AssignerKey: ak,
			Schedule:    lsch,
			Status:      TaskStatus_Scheduled,
		})
	}

	if err := datastore.Put(c, tesToCreate); err != nil {
		return nil, err
	}
	return tesToCreate, nil
}
