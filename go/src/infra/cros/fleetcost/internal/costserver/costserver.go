// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package costserver

import (
	"context"

	"google.golang.org/grpc"

	fleetcostpb "infra/cros/fleetcost/api"
)

// NewFleetCostFrontend returns
func NewFleetCostFrontend() fleetcostpb.FleetCostServer {
	return &FleetCostFrontend{}
}

// FleetCostFrontend is the fleet cost frontend.
type FleetCostFrontend struct{}

// Ping responds to ping.
func (f *FleetCostFrontend) Ping(context.Context, *fleetcostpb.PingRequest) (*fleetcostpb.PingResponse, error) {
	return &fleetcostpb.PingResponse{}, nil
}

// InstallServices installs services (such as the prpc server) into the frontend.
func InstallServices(costFrontend fleetcostpb.FleetCostServer, srv grpc.ServiceRegistrar) {
	fleetcostpb.RegisterFleetCostServer(srv, costFrontend)
}
