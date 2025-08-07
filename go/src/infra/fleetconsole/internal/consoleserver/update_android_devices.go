// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"
	"go.chromium.org/luci/server/sqldb"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	updateandroiddevices "go.chromium.org/infra/fleetconsole/internal/consoleserver/update_android_devices"
)

// UpdateAndroidDevices receives a LabResource message and process it.
// Maybe this shouldn't be part of FleetConsoleFrontend
func (frontend *FleetConsoleFrontend) UpdateAndroidDevices(ctx context.Context, req *fleetconsolerpc.UpdateAndroidDevicesRequest) (_ *fleetconsolerpc.UpdateAndroidDevicesResponse, err error) {
	defer func() {
		if err != nil {
			logging.Errorf(ctx, "UpdateAndroidDevices: %v", err)
		}
		err = grpcutil.GRPCifyAndLogErr(ctx, err)
	}()

	db := sqldb.MustGetDB(ctx)
	err = updateandroiddevices.UpdateAndroidDevices(ctx, db, req.Host)
	if err != nil {
		return nil, err
	}

	return &fleetconsolerpc.UpdateAndroidDevicesResponse{}, nil
}
