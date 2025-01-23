// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/consoleserver/filtering"
	"infra/fleetconsole/internal/consoleserver/sorting"
	"infra/fleetconsole/internal/devicemanagerclient"
)

// ListDevices lists devices provided via DeviceManager.
func (frontend *FleetConsoleFrontend) ListDevices(ctx context.Context, req *fleetconsolerpc.ListDevicesRequest) (*fleetconsolerpc.ListDevicesResponse, error) {
	deviceManagerClient, err := frontend.deviceManagerClient(ctx, frontend.cloudProject)
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}

	request := &api.ListDevicesRequest{
		Parent:    "",
		PageSize:  req.GetPageSize(),
		PageToken: req.GetPageToken(),
		Filter:    "",
	}

	response, err := deviceManagerClient.Leaser.ListDevices(ctx, request)
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}
	nextPageToken := response.GetNextPageToken()

	devicesFiltered, err := filtering.FilterDevices(devicemanagerclient.MapDevices(response.GetDevices()), req.GetFilter())
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}

	devices, err := sorting.SortDevices(devicesFiltered, req.OrderBy)
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}

	return &fleetconsolerpc.ListDevicesResponse{
		Devices:       devices,
		NextPageToken: nextPageToken,
	}, nil
}
