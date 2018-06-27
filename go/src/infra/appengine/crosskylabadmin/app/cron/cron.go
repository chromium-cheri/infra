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

// package cron implements handlers for appengine cron targets in this app.
//
// All actual logic related to fleet management should be implemented in the
// main fleet API. These handlers should only encapsulate the following bits of
// logic:
// - Calling other API as the appengine service account user.
// - Translating luci-config driven admin task parameters.

//go:generate cproto

package cron

import (
	"fmt"
	"math"
	"net/http"

	proto "github.com/golang/protobuf/proto"
	"go.chromium.org/gae/service/taskqueue"
	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/appengine/tq"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"

	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"infra/appengine/crosskylabadmin/app/frontend"
)

// TODO(pprabhu) Move these to luci-config (and out of this package).
const (
	// crosskylabadminProdHost is the prod AE instance of this app.
	crosskylabadminProdHost = "chromeos-skylab-bot-fleet.appspot.com"
	// backgroundTasksCount is the number of background tasks maintained against each bot.
	backgroundTasksCount = 3
	// backgroundTasksPriority is the swarming task priority of the created background tasks.
	//
	// This must be numerically smaller (i.e. more important) than the default task priority of 20.
	backgroundTasksPriority = 10
)

const (
	// cronTQ is the name of the push queue servicing cron requests.
	cronTQ = "crons"
)

// globalDispatcher stores the single instance of tq.Dispatcher to be used
// for dispatching cron requests to the cron push queue.
var globalDispatcher *tq.Dispatcher

// InstallHandlers installs handlers for cron jobs that are part of this app.
//
// All handlers serve paths under /internal/cron/*
// These handlers can only be called by appengine's cron service.
func InstallHandlers(r *router.Router, mwBase router.MiddlewareChain, dispatcher *tq.Dispatcher) {
	mwCron := mwBase.Extend(gaemiddleware.RequireCron)
	r.GET("/internal/cron/refresh-bots", mwCron, sendHTTPErrorResponse(refreshBotsCronHandler))
	r.GET("/internal/cron/ensure-background-tasks", mwCron, sendHTTPErrorResponse(ensureBackgroundTasksCronHandler))

	retryOptions := &taskqueue.RetryOptions{
		// Our handlers are idempotent, let cron deal with most failures by trying again
		// on the next trigger. Allow a small number of retries for transient Swarming API call failures.
		RetryLimit: 3,
	}
	dispatcher.RegisterTask(&RefreshBotsTask{}, refreshBotsTaskHandler, cronTQ, retryOptions)
	dispatcher.RegisterTask(&EnsureBackgroundTasksTask{}, ensureBackgroundTasksTaskHandler, cronTQ, retryOptions)
	globalDispatcher = dispatcher
}

// refreshBotsCronHandler refreshes the swarming bot information about the whole fleet.
//
// This handler can take up to 5 minutes to complete.
func refreshBotsCronHandler(c *router.Context) error {
	globalDispatcher.AddTask(c.Context, &tq.Task{
		Payload: &RefreshBotsTask{},
	})
	return nil
}

// refreshBotsTaskHandler handles the tasks dispatched by refreshBotsCronHandler.
func refreshBotsTaskHandler(c context.Context, _ proto.Message) (err error) {
	tsi := &frontend.TrackerServerImpl{}
	resp, err := tsi.RefreshBots(c, &fleet.RefreshBotsRequest{})
	if err != nil {
		return err
	}
	logging.Infof(c, "Successfully refreshed %d bots", len(resp.DutIds))
	return nil
}

func sendHTTPErrorResponse(f func(c *router.Context) error) func(*router.Context) {
	return func(c *router.Context) {
		if err := f(c); err != nil {
			http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		}
	}
}

// ensureBackgroundTasksCronHandler ensures that the configured number of admin tasks
// are pending against the fleet.
func ensureBackgroundTasksCronHandler(c *router.Context) error {
	count := int32(backgroundTasksCount)
	priority := int64(backgroundTasksPriority)
	if int(count) != backgroundTasksCount {
		return fmt.Errorf("Requested too many tasks: %d. Must be less than %d", count, math.MaxInt32)
	}

	globalDispatcher.AddTask(c.Context, &tq.Task{
		Payload: &EnsureBackgroundTasksTask{
			Requests: []*fleet.EnsureBackgroundTasksRequest{
				&fleet.EnsureBackgroundTasksRequest{
					Type:      fleet.TaskType_Cleanup,
					TaskCount: count,
					Priority:  priority,
				},
				&fleet.EnsureBackgroundTasksRequest{
					Type:      fleet.TaskType_Reset,
					TaskCount: count,
					Priority:  priority,
				},
				&fleet.EnsureBackgroundTasksRequest{
					Type:      fleet.TaskType_Repair,
					TaskCount: count,
					Priority:  priority,
				},
			},
		},
	})
	return nil
}

// ensureBackgroundTasksTaskHandler handles the tasks dispatched by ensureBackgroundTasksCronHandler
func ensureBackgroundTasksTaskHandler(c context.Context, qt proto.Message) error {
	reqs := qt.(*EnsureBackgroundTasksTask).Requests
	tsi := &frontend.TaskerServerImpl{}
	for _, req := range reqs {
		resp, err := tsi.EnsureBackgroundTasks(c, req)
		if err != nil {
			return err
		}
		logging.Infof(c, "Scheduled background %s tasks for %d bots", req.Type.String(), len(resp.BotTasks))
		numIncompleteBots := 0
		for _, bt := range resp.BotTasks {
			if len(bt.Tasks) != int(req.TaskCount) {
				numIncompleteBots = numIncompleteBots + 1
			}
		}
		if numIncompleteBots > 0 {
			return fmt.Errorf("Scheduled insufficient tasks for %d / %d bots", numIncompleteBots, len(resp.BotTasks))
		}
	}
	return nil
}
