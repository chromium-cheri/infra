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

// Package queue implements handlers for taskqueue jobs in this app.
//
// All actual logic are implemented in tasker layer.
package queue

import (
	"net/http"

	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"

	"infra/appengine/cros/lab_inventory/app/clients"
)

// InstallHandlers installs handlers for queue jobs that are part of this app.
//
// All handlers serve paths under /internal/queue/*
func InstallHandlers(r *router.Router, mwBase router.MiddlewareChain) {
	r.POST(
		"/internal/task/bq/labconfig/*ignored",
		mwBase.Extend(gaemiddleware.RequireTaskQueue("flush-labconfig-to-bq")),
		logAndSetHTTPErr(uploadLabConfigToBqHandler),
	)
}

func uploadLabConfigToBqHandler(c *router.Context) (err error) {
	r := c.Request
	if r.Form == nil {
		r.ParseForm()
	}
	hostnames, ok := r.Form["hostnames"]
	if !ok {
		return errors.New("invalud task request: missing hostnames")
	}
	if err := clients.UploadLabConfigToBq(c.Context, hostnames); err != nil {
		logging.Infof(c.Context, "fail to upload labconfig of %#v to bq: %s ", hostnames, err.Error())
		return err
	}
	logging.Infof(c.Context, "Successfully run repair job for %#v", hostnames)
	return nil
}

func logAndSetHTTPErr(f func(c *router.Context) error) func(*router.Context) {
	return func(c *router.Context) {
		if err := f(c); err != nil {
			http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
		}
	}
}
