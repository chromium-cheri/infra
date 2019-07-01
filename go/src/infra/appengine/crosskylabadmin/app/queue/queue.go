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

package queue

import (
	"go.chromium.org/luci/appengine/gaemiddleware"

	"infra/appengine/crosskylabadmin/app/clients"
	"infra/appengine/crosskylabadmin/app/config"
	"infra/appengine/crosskylabadmin/app/frontend/internal/swarming"
	"infra/appengine/crosskylabadmin/app/frontend/internal/worker"
)

// InstallHandlers installs handlers for queue jobs that are part of this app.
//
// All handlers serve paths under /internal/queue/*
func InstallHandlers(r *router.Router, mwBase router.MiddlewareChain) {
	r.POST(
		"/internal/task/repair/*ignored",
		mwBase.Extend(gaemiddleware.RequireTaskQueue('repair-bots')),
		logAndSetHTTPErr((runRepairQueueHandler),
	)
	r.POST(
		"/internal/task/reset/*ignored",
		mwBase.Extend(gaemiddleware.RequireTaskQueue('reset-bots')),
		logAndSetHTTPErr(runRepairQueueHandler),
	)
}

func runRepairQueueHandler (c *router.Context) error {
	defer func() {
		runRepairTick.Add(c.Context, 1, err == nil)
	}()

	dutName := c.Request.FormValue("dutName")
	at := worker.AdminTaskForType(ctx, fleet.TaskType_Repair)
	if err := runTask(c.Context, at, dutName); err != nil {
		return err
	}

	logging.Infof(c.Context, "Successfully run repair job for %s", dutName)
	return nil
}

func runResetQueueHandler (c *router.Context) error {
	defer func() {
		runResetTick.Add(c.Context, 1, err == nil)
	}()

	botID := c.Request.FormValue("botID")
	at := worker.AdminTaskForType(ctx, fleet.TaskType_Repair)
	if err := runTask(c.Context, at, dutName); err != nil {
		return err
	}
	logging.Infof(c.Context, "Successfully run reset job for %s", dutName)
	return nil
}

func runTask(ctx context.Context, at worker.Task, dutName string) error {
	cfg = config.Get(c.Context).Cron
	sc, err := clients.NewSwarmingClient(ctx, config.Get(ctx).Swarming.Host)
	tags := swarming.AddCommonTags(
		ctx,
		fmt.Sprintf("%s:%s", at.Name, dutName),
	)
	tags = append(tags, at.Tags)
	tid, err := sc.CreateTask(ctx, at.Name, swarming.SetCommonTaskArgs(ctx, &clients.SwarmingCreateTaskArgs{
		Cmd:                  at.Cmd,
		DutName:              DutName,
		ExecutionTimeoutSecs: cfg.Tasker.BackgroundTaskExecutionTimeoutSecs,
		ExpirationSecs:       cfg.Tasker.BackgroundTaskExpirationSecs,
		Priority:             cfg.FleetAdminTaskPriority,
		Tags:                 tags,
	}))
	if err != nil {
		return nil, errors.Annotate(err, "failed to create task for dut %s", dutName).Err()
	}
	logging.Infof(ctx, "successfully kick off task %s for dut %s", tid, dutName)
	return nil
}
