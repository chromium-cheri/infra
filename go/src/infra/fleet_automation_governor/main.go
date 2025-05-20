// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package main

import (
	"context"
	"net/http"

	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/cron"
	"go.chromium.org/luci/server/module"
	"go.chromium.org/luci/server/router"
)

func main() {
	modules := []module.Module{
		cron.NewModuleFromFlags(),
	}
	server.Main(nil, modules, func(srv *server.Server) error {
		srv.Routes.POST("/run-task", nil, func(c *router.Context) {
			runTaskHandler(srv.Context, c.Writer, c.Request)
		})
		return nil
	})
}

// handles the /exec endpoint.
func runTaskHandler(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	// Set the content type and write the response.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}
