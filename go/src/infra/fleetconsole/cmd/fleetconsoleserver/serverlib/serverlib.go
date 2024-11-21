// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package serverlib contains the main server loop and the modules used.
package serverlib

import (
	"strconv"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server"
	"go.chromium.org/luci/server/gaeemulation"
	"go.chromium.org/luci/server/module"

	"infra/fleetconsole/cmd/fleetconsoleserver/flags"
	"infra/fleetconsole/internal/consoleserver"
	"infra/fleetconsole/internal/devicemanagerclient"
)

// Modules is the slice of luci server modules used by the fleet console.
func Modules() []module.Module {
	return []module.Module{
		gaeemulation.NewModuleFromFlags(),
	}
}

// ServerMain is the server setup.
func ServerMain(srv *server.Server) error {
	logging.Infof(srv.Context, "Begin initialization of console server.")
	consoleFrontend := consoleserver.NewFleetConsoleFrontend().(*consoleserver.FleetConsoleFrontend)
	consoleserver.InstallServices(consoleFrontend, srv)

	err := RegisterDeviceManagerClient(srv, consoleFrontend)
	if err != nil {
		return errors.Annotate(err, "registering device manager client").Err()
	}

	logging.Infof(srv.Context, "End initialization of console server.")
	return nil
}

func RegisterDeviceManagerClient(srv *server.Server, consoleFrontend *consoleserver.FleetConsoleFrontend) error {
	deviceManagerAddr := devicemanagerclient.DMProdURL
	deviceManagerPort := devicemanagerclient.DMLeasesPort
	if *flags.UseLocalDeviceManager {
		deviceManagerAddr = "localhost"
		deviceManagerPort = 8800
	}
	if *flags.DeviceManagerAddr != "" {
		res := strings.Split(*flags.DeviceManagerAddr, ":")
		deviceManagerAddr = res[0]
		port, err := strconv.Atoi(res[1])
		if err != nil {
			return errors.Annotate(err, "parsing device manager port from flag").Err()
		}

		deviceManagerPort = port
	}
	logging.Infof(srv.Context, "Initializing device manager client with address: %s:%d", deviceManagerAddr, deviceManagerPort)
	deviceManagerClient, err := devicemanagerclient.NewClient(srv.Context, deviceManagerAddr, deviceManagerPort)
	if err != nil {
		return errors.Annotate(err, "configuring device manager client").Err()
	}
	consoleserver.SetDeviceManagerClient(consoleFrontend, deviceManagerClient)
	return nil
}
