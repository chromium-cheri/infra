// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"google.golang.org/grpc"

	// TODO(gregorynisbet): Long term, this is not the client library that we want to use to
	//                      call device manager. We should reserve it for Scheduke's integration needs.
	dmClient "infra/device_manager/client"
	"infra/fleetconsole/api/fleetconsolerpc"
)

// NewFleetConsoleFrontend creates a new fleet console frontend.
func NewFleetConsoleFrontend() fleetconsolerpc.FleetConsoleServer {
	return &FleetConsoleFrontend{}
}

// FleetConsoleFrontend is the fleet console frontend.
type FleetConsoleFrontend struct {
	fleetconsolerpc.UnimplementedFleetConsoleServer

	deviceManagerClient *dmClient.Client
}

// InstallServices installs services into the server.
func InstallServices(consoleFrontend fleetconsolerpc.FleetConsoleServer, srv grpc.ServiceRegistrar) {
	fleetconsolerpc.RegisterFleetConsoleServer(srv, consoleFrontend)
}

// SetDeviceManagerClient sets the device manager client.
func SetDeviceManagerClient(consoleFrontend *FleetConsoleFrontend, deviceManagerClient *dmClient.Client) {
	consoleFrontend.deviceManagerClient = deviceManagerClient
}
