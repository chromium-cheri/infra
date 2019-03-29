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

// Package backend implements the core logic of Arquebus service.
package backend

import (
	"context"
	"fmt"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/appengine/tq"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"infra/appengine/arquebus/app/backend/model"
	"infra/appengine/arquebus/app/config"
)

var (
	dispatcher = tq.Dispatcher{BaseURL: "/internal/tq/"}
)

// Dispatcher returns the dispatcher instance to be used by all other
// modules to interact with the backend module.
func Dispatcher() *tq.Dispatcher {
	return &dispatcher
}

// InstallHandlers installs TaskQueue handlers into a given task queue.
func InstallHandlers(r *router.Router, m router.MiddlewareChain) {
	dispatcher.RegisterTask(
		&ScheduleAssignerTask{}, scheduleAssignerTaskHandler,
		"schedule-assigners", nil,
	)
	dispatcher.RegisterTask(
		&RunAssignerTask{}, runAssignerTaskHandler,
		"run-assigners", nil,
	)
	dispatcher.InstallRoutes(r, m)
}

// GetAllAssigners returns all assigners.
func GetAllAssigners(c context.Context) ([]*model.Assigner, error) {
	return model.GetAllAssigners(c)
}

// GetAssigner returns the Assigner matching with a given ID.
func GetAssigner(c context.Context, aid string) (*model.Assigner, error) {
	return model.GetAssigner(c, aid)
}

// UpdateAssigners updates all the Assigner entities, based on the configs, and
// remove the assigners of which configs no longer exist.
func UpdateAssigners(c context.Context, cfgs []*config.Assigner, rev string) error {
	// TODO(crbug/849469): validate the input configs. It's possible that
	// an existing, valid config becomes invalid due to application code
	// changes.
	return model.UpdateAssigners(c, cfgs, rev)
}

//////////////////////////////////////////////////////////////////////////////
//
// TaskQueue handlers

// scheduleAssignerTaskHandler ensures that a given assigner has at least
// one task scheduled.
func scheduleAssignerTaskHandler(c context.Context, tqTask proto.Message) error {
	msg := tqTask.(*ScheduleAssignerTask)
	aid := msg.AssignerId
	tes, err := model.CreateSchedules(c, aid)
	if err != nil {
		return err
	}

	// CloudTask returns INVALID_TASK_NAME error if a named task is added
	// within a transaction. If scheduleRuns() fails, the task will never
	// be processed.
	if err := scheduleRuns(c, aid, tes); err != nil {
		logging.Errorf(c, "Failed to schedule a run: %s", err)
	}
	return err
}

// scheduleRuns creates RunAssignerTask(s) with the ETA of given Task
// entities.
func scheduleRuns(c context.Context, aid string, tes []*model.Task) error {
	tasks := make([]*tq.Task, 0, len(tes))
	for _, te := range tes {
		tasks = append(tasks, &tq.Task{
			Payload: &RunAssignerTask{
				AssignerId: aid,
				TaskId:     te.ID,
			},
			DeduplicationKey: fmt.Sprintf("%d", te.ID),
			ETA:              te.Schedule,
		})
	}

	if err := Dispatcher().AddTask(c, tasks...); err != nil {
		return err
	}
	return nil
}

func runAssignerTaskHandler(c context.Context, tqTask proto.Message) error {
	// TODO(crbug/849469): implement this
	return nil
}
