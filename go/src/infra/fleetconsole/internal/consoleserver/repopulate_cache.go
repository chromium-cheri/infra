// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/grpcutil"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/devicemanagerclient"
)

// The sql library doesn't support more than this number of parameters
const maxQueryParametersCount = 65535

func (frontend *FleetConsoleFrontend) RepopulateCache(ctx context.Context, req *fleetconsolerpc.RepopulateCacheRequest) (_ *fleetconsolerpc.RepopulateCacheResponse, err error) {
	defer func() { err = grpcutil.GRPCifyAndLogErr(ctx, err) }()
	if err := frontend.dbConnection.Ping(); err != nil {
		return nil, errors.Annotate(err, "pinging db").Err()
	}

	deviceManagerClient, err := frontend.deviceManagerClient(ctx, frontend.cloudProject)
	devices, err := getAllDevices(ctx, deviceManagerClient)
	if err != nil {
		return nil, err
	}
	logging.Infof(ctx, "Got %d devices", len(devices))

	saveDevices(ctx, frontend.dbConnection, devices)

	err = deleteOtherDevices(ctx, frontend.dbConnection, devices)
	if err != nil {
		logging.Warningf(ctx, "Error while deleting old devices", err)
	}

	return &fleetconsolerpc.RepopulateCacheResponse{}, nil
}

func getAllDevices(ctx context.Context, deviceManagerClient *devicemanagerclient.Client) ([]*api.Device, error) {
	var devices []*api.Device
	nextPageToken := ""
	for {
		res, err := deviceManagerClient.Leaser.ListDevices(ctx, &api.ListDevicesRequest{
			PageToken: nextPageToken,
		})
		if err != nil {
			return nil, err
		}

		devices = append(devices, res.Devices...)

		nextPageToken = res.GetNextPageToken()
		if nextPageToken == "" {
			break
		}
	}
	return devices, nil
}

func saveDevices(ctx context.Context, dbConnection *sql.DB, devices []*api.Device) {
	q := `INSERT INTO "Devices" (
			id,
			dut_id,
			host,
			port,
			type,
			state,
			labels
		)
		VALUES %s
		ON CONFLICT (id) DO UPDATE SET
			dut_id=EXCLUDED.dut_id,
			host=EXCLUDED.host,
			port=EXCLUDED.port,
			type=EXCLUDED.type,
			state=EXCLUDED.state,
			labels=EXCLUDED.labels
		`

	var args []any
	var port string
	for _, device := range devices {
		if len(args) > maxQueryParametersCount-7 {
			_, err := dbConnection.ExecContext(ctx, fmt.Sprintf(q, getValuesString(len(args))), args...)
			if err != nil {
				logging.Warningf(ctx, "Failed to write device %v\n", err)
			}

			args = args[:0]
		}

		if device.Address != nil {
			port = fmt.Sprintf("%d", device.Address.Port)
		} else {
			port = ""
		}
		args = append(args,
			device.Id,
			device.DutId,
			device.Address.Host,
			port,
			device.Type,
			device.State,
			device.HardwareReqs.SchedulableLabels,
		)
	}

	_, err := dbConnection.ExecContext(ctx, fmt.Sprintf(q, getValuesString(len(args))), args...)
	if err != nil {
		logging.Warningf(ctx, "Failed to write device %v\n", err)
	}
}

func getValuesString(lenValues int) string {
	var values []string
	for i := 0; i < lenValues/7; i++ {
		startIdx := i * 7
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)", startIdx+1, startIdx+2, startIdx+3, startIdx+4, startIdx+5, startIdx+6, startIdx+7))
	}

	return strings.Join(values, ", ")
}

func deleteOtherDevices(ctx context.Context, dbConnection *sql.DB, devices []*api.Device) error {
	deviceIds := make([]string, len(devices))
	for i, d := range devices {
		deviceIds[i] = fmt.Sprintf("'%s'", d.Id)
	}

	res, err := dbConnection.ExecContext(
		ctx,
		fmt.Sprintf(`DELETE FROM "Devices" where id NOT IN (%s)`, strings.Join(deviceIds, ", ")),
	)
	if err != nil {
		return err
	}

	n, err := res.RowsAffected()
	logging.Infof(ctx, "Deleted %d devices\n", n)
	return err

}
