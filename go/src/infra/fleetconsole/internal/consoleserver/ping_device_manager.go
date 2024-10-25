// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/logging"

	"infra/fleetconsole/api/fleetconsolerpc"
)

// nonexistentLeaseID is a lease ID that doesn't exist.
const nonexistentLeaseID = "e82ece4d-510b-4171-a890-83d2ec8ac9d8"

// PingDeviceManager pings device manager.
func (frontend *FleetConsoleFrontend) PingDeviceManager(ctx context.Context, req *fleetconsolerpc.PingDeviceManagerRequest) (*fleetconsolerpc.PingDeviceManagerResponse, error) {
	err := frontend.deviceManagerClient.Release(ctx, nonexistentLeaseID)
	logging.Infof(ctx, "device manager: %v\n", err)
	return &fleetconsolerpc.PingDeviceManagerResponse{}, nil
}
