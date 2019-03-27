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

package cron

import (
	"fmt"
	"net/http"

	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/appengine/tq"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"infra/appengine/arquebus/app/backend"
	"infra/appengine/arquebus/app/config"
)

// requestContext is used to add helper methods.
type requestContext router.Context

// err sets status to 500 and puts a given error message in response.
func (c *requestContext) err(e error, msg string, args ...interface{}) {
	args = append(args, e)
	body := fmt.Sprintf(msg, args...)
	logging.Errorf(c.Context, "HTTP %d: %s", 500, body)
	http.Error(c.Writer, body, 500)
}

// ok sets status to 200 and puts "OK" in response.
func (c *requestContext) ok() {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(200)
	fmt.Fprintln(c.Writer, "OK")
}

func updateAssigners(c *router.Context) {
	rc := requestContext(*c)
	ctx := c.Context
	cfgs := config.Get(ctx).Assigners
	rev := config.GetConfigRevision(ctx)

	task := &tq.Task{
		Payload: &backend.UpdateAssignersTask{
			AssignerConfigs: cfgs,
			Revision:        rev,
		},
	}
	if err := backend.Dispatcher().AddTask(ctx, task); err != nil {
		rc.err(err, "failed to add tasks to task queue")
		return
	}
	rc.ok()
}

func scheduleAssigners(c *router.Context) {
	rc := requestContext(*c)
	ctx := c.Context
	aes, err := backend.GetAllAssigners(ctx)
	if err != nil {
		rc.err(err, "failed to retrieve assigners.")
		return
	}

	tasks := make([]*tq.Task, 0, len(aes))
	for _, ae := range aes {
		tasks = append(tasks, &tq.Task{
			Payload: &backend.ScheduleAssignerTask{
				AssignerId: ae.ID,
			},
		})
	}
	if err := backend.Dispatcher().AddTask(ctx, tasks...); err != nil {
		rc.err(err, "failed to add tasks to task queue")
		return
	}
	rc.ok()
}

//
// InstallHandlers installs handlers for cron jobs that are part of this app.
//
// All handlers serve paths under /internal/cron/*
// These handlers can only be called by appengine's cron service.
func InstallHandlers(r *router.Router, mwBase router.MiddlewareChain) {
	m := mwBase.Extend(gaemiddleware.RequireCron)
	r.GET("/internal/cron/update-assigners", m, updateAssigners)
	r.GET("/internal/cron/schedule-assigners", m, scheduleAssigners)
}
