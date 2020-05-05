// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"net/http"

	"golang.org/x/net/context"

	luciconfig "go.chromium.org/luci/config"
	"go.chromium.org/luci/grpc/prpc"
	crimson "go.chromium.org/luci/machine-db/api/crimson/v1"
	"go.chromium.org/luci/server/auth"
)

// CfgInterfaceFactory is a contsructor for a luciconfig.Interface
// For potential unittest usage
type CfgInterfaceFactory func(ctx context.Context) luciconfig.Interface

// MachineDBInterfaceFactory is a constructor for a crimson.CrimsonClient
// For potential unittest usage
type MachineDBInterfaceFactory func(ctx context.Context, host string) (crimson.CrimsonClient, error)

// FleetServerImpl implements the configuration server interfaces.
type FleetServerImpl struct {
	cfgInterfaceFactory       CfgInterfaceFactory
	machineDBInterfaceFactory MachineDBInterfaceFactory
}

func (cs *FleetServerImpl) newMachineDBInterfaceFactory(ctx context.Context, host string) (crimson.CrimsonClient, error) {
	if cs.machineDBInterfaceFactory != nil {
		return cs.machineDBInterfaceFactory(ctx, host)
	}
	t, err := auth.GetRPCTransport(ctx, auth.AsSelf)
	if err != nil {
		return nil, err
	}
	pclient := &prpc.Client{
		C:    &http.Client{Transport: t},
		Host: host,
	}
	return crimson.NewCrimsonPRPCClient(pclient), nil
}
