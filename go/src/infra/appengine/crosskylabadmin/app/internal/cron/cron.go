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

package cron

import (
	fleet "infra/appengine/crosskylabadmin/api/fleet/v1"
	"net/http"
	"time"

	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"
)

// crosskylabadminProdHost is the prod AE instance of this app.
//
// TODO(pprabhu) Move this to luci-config (and out of this internal package).
const crosskylabadminProdHost = "chromeos-skylab-bot-fleet.appspot.com"

// InitHandlers installs handlers for cron jobs that are part of this app.
//
// All handlers serve paths under /internal/cron/*
// These handlers do not enforce any authentication on the caller. Access should be
// restricted to admin users via appengine directives.
func InitHandlers(r *router.Router, mwBase router.MiddlewareChain) {
	mwCron := mwBase.Extend(gaemiddleware.RequireCron)
	r.GET("/internal/cron/refresh-bots", mwCron, sendHTTPErrorResponse(refreshBots))
}

// refreshBots calls the RefreshBots endpoint.
//
// cron should call this handler no more than once every 5 minutes.
func refreshBots(c *router.Context) error {
	c.Context, _ = context.WithDeadline(c.Context, time.Now().Add(5*time.Minute))
	t, err := auth.GetRPCTransport(c.Context, auth.AsSelf)
	if err != nil {
		return errors.Annotate(err, "could not get RPC transport").Err()
	}
	client := fleet.NewTrackerPRPCClient(&prpc.Client{
		C:    &http.Client{Transport: t},
		Host: crosskylabadminProdHost,
	})

	resp, err := client.RefreshBots(c.Context, &fleet.RefreshBotsRequest{})
	if err != nil {
		return errors.Annotate(err, "failed to refresh all bots").Err()
	}
	logging.Infof(c.Context, "Successfully refreshed %d bots", len(resp.DutIds))
	return nil
}

func sendHTTPErrorResponse(f func(c *router.Context) error) func(*router.Context) {
	return func(c *router.Context) {
		if err := f(c); err != nil {
			http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		}
	}
}
