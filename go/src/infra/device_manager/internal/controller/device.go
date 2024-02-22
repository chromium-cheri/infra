// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"database/sql"
	"net"
	"strconv"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/device_manager/internal/model"
)

// GetDevice gets a Device from the database based on GetDeviceRequest.
func GetDevice(ctx context.Context, db *sql.DB, r *api.GetDeviceRequest) (*api.Device, error) {
	device, err := model.GetDeviceByName(ctx, db, r.Name)
	if err != nil {
		return &api.Device{}, err
	}

	addr, err := convertDeviceAddressToApiFormat(ctx, device.DeviceAddress)
	if err != nil {
		logging.Errorf(ctx, err.Error())
		addr = &api.DeviceAddress{}
	}

	deviceProto := &api.Device{
		Id:      device.ID,
		Address: addr,
		Type:    convertDeviceTypeToApiFormat(ctx, device.DeviceType),
		State:   convertDeviceStateToApiFormat(ctx, device.DeviceState),
	}
	return deviceProto, nil
}

// convertDeviceAddressToApiFormat takes a net address string and converts it.
//
// The format is defined by the DeviceAddress proto. It does a basic split of
// Host and Port and uses the net package. This package supports IPv4 and IPv6.
func convertDeviceAddressToApiFormat(ctx context.Context, addr string) (*api.DeviceAddress, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return &api.DeviceAddress{}, errors.Annotate(err, "failed to split host and port %s", addr).Err()
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return &api.DeviceAddress{}, errors.Annotate(err, "port %s is not convertible to integer", portStr).Err()
	}

	return &api.DeviceAddress{
		Host: host,
		Port: int32(port),
	}, nil
}

// convertDeviceTypeToApiFormat takes a string and converts it to DeviceType.
func convertDeviceTypeToApiFormat(ctx context.Context, deviceType string) api.DeviceType {
	return api.DeviceType(api.DeviceType_value[deviceType])
}

// convertDeviceStateToApiFormat takes a string and converts it to DeviceState.
func convertDeviceStateToApiFormat(ctx context.Context, state string) api.DeviceState {
	return api.DeviceState(api.DeviceState_value[state])
}
