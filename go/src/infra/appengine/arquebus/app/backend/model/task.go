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

// TaskStatus represents the status of an Assigner task.
type TaskStatus string

const (
	// TaskStatusScheduled means that the task has been scheduled, but
	// has not yet.
	TaskStatusScheduled TaskStatus = "SCHEDULED"
	// TaskStatusRunning means that the task is running.
	TaskStatusRunning TaskStatus = "RUNNING"
	// TaskStatusSucceeded means that the task was completed successfully.
	TaskStatusSucceeded TaskStatus = "SUCCEDDED"
	// TaskStatusFailed means that the task was failed.
	TaskStatusFailed TaskStatus = "FAILED"
	// TaskStatusCancelled means that the task was cancelled before
	// starting.
	TaskStatusCancelled TaskStatus = "CANCELLED"
)

type logEntry struct {
	Timestamp time.Time
	Message   string
}

const taskKind = "Task"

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
	Ended  time.Time `gae:",noindex"`
	Status TaskStatus
	// Logs are an optional list of log entries, each is printed in
	// a separate line in UI.
	Logs []*logEntry `gae:",noindex"`
}

// WriteLogln appends a new line with a given message into the Task entity.
func (te *Task) WriteLogln(format string, args ...interface{}) {
	te.Logs = append(te.Logs, &logEntry{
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

// GetTasks returns at most a given number of Task entities for the Assigner.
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

// GetScheduledTasks returns all of the scheduled tasks for the Assigner.
func GetScheduledTasks(c context.Context, ae *Assigner) ([]*Task, error) {
	var tes []*Task
	parent := GenAssignerKey(c, ae)
	q := datastore.NewQuery(taskKind).Ancestor(parent)
	q = q.Eq("Status", TaskStatusScheduled).Order("-Schedule")

	if err := datastore.GetAll(c, q, &tes); err != nil {
		return nil, err
	}
	return tes, nil
}
