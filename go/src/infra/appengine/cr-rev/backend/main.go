// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Frontend service handles home page, API and redirects. Static files are
// served by GAE directly (configured in app.yaml).
package main

import (
	"net/http"

	"google.golang.org/appengine"

	"go.chromium.org/luci/appengine/gaemiddleware"
	"go.chromium.org/luci/appengine/gaemiddleware/standard"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/server/router"

	"infra/appengine/cr-rev/config"
)

func main() {
	r := router.New()
	base := standard.Base()
	cron := base.Extend(gaemiddleware.RequireCron)

	standard.InstallHandlers(r)

	r.GET("/internal/cron/import-config", cron,
		func(c *router.Context) {
			if err := config.Set(c.Context); err != nil {
				errors.Log(c.Context, err)
			}
			c.Writer.WriteHeader(http.StatusOK)
		},
	)

	http.DefaultServeMux.Handle("/", r)
	appengine.Main()
}
