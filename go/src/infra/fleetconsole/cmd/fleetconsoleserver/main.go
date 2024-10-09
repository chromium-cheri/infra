// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main is the entrypoint to the fleet console server.
package main

import (
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"

	"infra/fleetconsole/internal/consoleserver"
)

func main() {
	mods := []module.Module{
		gaeemulation.NewModuleFromFlags(),
	}

	server.Main(nil, mods, func(srv *server.Server) error {
		logging.Infof(srv.Context, "Begin initialization of console server.")
		consoleFrontend := consoleserver.NewFleetConsoleFrontend()
		consoleserver.InstallServices(consoleFrontend, srv)
		logging.Infof(srv.Context, "End initialization of console server.")
		return nil
	})
}
