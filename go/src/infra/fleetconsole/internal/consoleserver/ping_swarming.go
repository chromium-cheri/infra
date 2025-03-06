// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	apipb "go.chromium.org/luci/swarming/proto/api_v2"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
)

// PingSwarming pings Swarming.
func (frontend *FleetConsoleFrontend) PingSwarming(ctx context.Context, req *fleetconsolerpc.PingSwarmingRequest) (_ *fleetconsolerpc.PingSwarmingResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	swarmingClient, err := frontend.swarmingClient(ctx, frontend.cloudProject)
	if err != nil {
		return nil, errors.Annotate(err, "ping Swarming").Err()
	}

	start := float64(time.Now().Unix())
	_, err = swarmingClient.CountTasks(ctx, start, apipb.StateQuery_QUERY_ALL, []string{})
	if err != nil {
		logging.Infof(ctx, "Swarming: %v\n", err)
		return nil, errors.Annotate(err, "ping Swarming").Err()
	}
	return &fleetconsolerpc.PingSwarmingResponse{}, nil
}
