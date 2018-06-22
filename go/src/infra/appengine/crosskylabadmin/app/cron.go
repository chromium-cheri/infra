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

package app

import (
	"net/http"

	"go.chromium.org/luci/server/router"
)

// InitCronHandlers installs handlers for cron jobs that are part of this app.
// All the handlers serve paths under /internal/cron/*
// These handlers do not enforce any authentication on the caller.
func InitCronHandlers(r *router.Router, mwBase router.MiddlewareChain) router.MiddlewareChain {
	r.GET("/internal/cron/refresh-bots", mwBase, sendHTTPErrorResponse(cronRefreshBots))
	return mwBase
}

func cronRefreshBots(c *router.Context) error {
	return nil
}

func sendHTTPErrorResponse(f func(c *router.Context) error) func(*router.Context) {
	return func(c *router.Context) {
		if err := f(c); err != nil {
			http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		}
	}
}
