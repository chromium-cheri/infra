// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net/http"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/config/server/cfgmodule"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"

	"infra/appengine/weetbix/internal/config"
)

func main() {
	modules := []module.Module{
		cfgmodule.NewModuleFromFlags(),
		cron.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		basemw := router.NewMiddlewareChain()
		srv.Routes.GET("/", basemw, func(c *router.Context) {
			logging.Debugf(c.Context, "Hello world")
			cfg, err := config.Get(c.Context)
			if err != nil {
				http.Error(c.Writer, "Internal server error", http.StatusInternalServerError)
				return
			}
			c.Writer.Write([]byte("Hello, world! This is Weetbix. Configured Monorail host: " + cfg.GetMonorailHostname()))
		})

		// GAE crons.
		cron.RegisterHandler("read-config", func(ctx context.Context) error {
			return config.Update(ctx)
		})

		return nil
	})
}
