// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/limiter"
	"go.chromium.org/luci/server/module"

	"infra/vm_leaser/internal/cron"
)

func main() {
	modules := []module.Module{
		gaeemulation.NewModuleFromFlags(),
		limiter.NewModuleFromFlags(),
	}

	server.Main(nil, modules, func(srv *server.Server) error {
		srv.Context = gologger.StdConfig.Use(srv.Context)
		srv.Context = logging.SetLevel(srv.Context, logging.Debug)

		logging.Infof(srv.Context, "Registering cron server.")
		cron.RegisterCronServer(srv)
		return nil
	})
}
