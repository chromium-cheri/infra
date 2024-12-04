// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/consoleserver/sorting"
)

var mockDevices []*fleetconsolerpc.Device = GetMockDevices() // cached in memory

// ListDevices lists devices provided via DeviceManager.
func (frontend *FleetConsoleFrontend) ListDevices(ctx context.Context, req *fleetconsolerpc.ListDevicesRequest) (*fleetconsolerpc.ListDevicesResponse, error) {
	d := mockDevices

	devices, err := sorting.SortDevices(d, req.OrderBy)

	if err != nil {
		return nil, err
	}

	return &fleetconsolerpc.ListDevicesResponse{
		Devices:       devices,
		NextPageToken: "",
	}, nil
}
