// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"fmt"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/appstatus"
	"go.chromium.org/luci/server/secrets"
	"google.golang.org/grpc/codes"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/consoleserver/filtering"
	"infra/fleetconsole/internal/consoleserver/sorting"
	"infra/fleetconsole/internal/devicemanagerclient"
)

const maxPageSize int = 50

// ListDevices lists devices provided via DeviceManager.
func (frontend *FleetConsoleFrontend) ListDevices(ctx context.Context, req *fleetconsolerpc.ListDevicesRequest) (*fleetconsolerpc.ListDevicesResponse, error) {
	deviceManagerClient, err := frontend.deviceManagerClient(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}

	afterDeviceID, err := pageTokenToDeviceID(ctx, req.PageToken)
	if err != nil {
		return nil, err
	}

	d, err := deviceManagerClient.Leaser.ListDevices(ctx, &api.ListDevicesRequest{})

	if err != nil {
		return nil, err
	}

	devicesFiltered, err := filtering.FilterDevices(devicemanagerclient.MapDevices(d.Devices), req.Filter)

	if err != nil {
		return nil, err
	}

	devices, err := sorting.SortDevices(devicesFiltered, req.OrderBy)

	if err != nil {
		return nil, err
	}

	pageSize := maxPageSize
	if req.PageSize != 0 {
		pageSize = min(int(req.PageSize), maxPageSize)
	}

	devicesPage, err := getPage(devices, afterDeviceID, pageSize)

	if err != nil {
		return nil, err
	}

	nextPageToken := ""
	if len(devicesPage) > 0 && devicesPage[len(devicesPage)-1].Id != devices[len(devices)-1].Id { // not reached the end of the collection yet
		deviceId := devicesPage[len(devicesPage)-1].Id
		nextPageToken, err = deviceIdToPageToken(ctx, deviceId)
		if err != nil {
			return nil, err
		}
	}

	return &fleetconsolerpc.ListDevicesResponse{
		Devices:       devicesPage,
		NextPageToken: nextPageToken,
	}, nil
}

// cryptoAdditionalData is used to verify integrity of the page tokens.
var cryptoAdditionalData = []byte("cv-proto-token")

func pageTokenToDeviceID(ctx context.Context, pageToken string) (string, error) {
	if pageToken == "" {
		return "", nil
	}

	pageTokenBytes, err := secrets.URLSafeDecrypt(ctx, pageToken, cryptoAdditionalData)

	if err != nil {
		return "", appstatus.Attachf(err, codes.InvalidArgument, "invalid page token")
	}

	return string(pageTokenBytes), nil
}

func deviceIdToPageToken(ctx context.Context, pageToken string) (string, error) {
	nextPageToken, err := secrets.URLSafeEncrypt(ctx, []byte(pageToken), cryptoAdditionalData)

	if err != nil {
		return "", errors.Annotate(err, "failed to encrypt page token").Err()
	}

	return nextPageToken, nil
}

func getPage(devices []*fleetconsolerpc.Device, afterDeviceID string, pageSize int) ([]*fleetconsolerpc.Device, error) {
	if afterDeviceID == "" {
		return devices[0:min(pageSize, len(devices))], nil
	}

	for i, v := range devices {
		if v.Id == afterDeviceID {
			return devices[i+1 : min(i+1+pageSize, len(devices))], nil
		}
	}
	return nil, fmt.Errorf("couldn't find device id: %s", afterDeviceID)
}
