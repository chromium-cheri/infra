// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"database/sql"

	"go.chromium.org/luci/common/logging"
)

// DeviceData is used to pass data to the HTML template.
type DeviceData struct {
	Records []Device
}

// visit contains a single row from the visits table in the database.
// Each visit includes a timestamp.
type Device struct {
	Id            string
	DeviceAddress string
	DeviceType    string
	DeviceState   string
}

// GetDevice gets a Device from the database by name.
func GetDevice(ctx context.Context, db *sql.DB, deviceName string) (Device, error) {
	stmt, err := db.PrepareContext(ctx, `
		SELECT
			id,
			device_address,
			device_type,
			device_state
		FROM "Devices"
		WHERE id=$1;`)
	if err != nil {
		logging.Errorf(ctx, "GetDevice: failed to prepare select statement: %s", err)
		return Device{}, err
	}
	defer stmt.Close()

	var device Device
	err = stmt.QueryRowContext(ctx, deviceName).Scan(
		&device.Id,
		&device.DeviceAddress,
		&device.DeviceType,
		&device.DeviceState,
	)
	if err != nil {
		logging.Errorf(ctx, "GetDevice: failed to get Device %s: %s", deviceName, err)
		return device, err
	}

	return device, nil
}
