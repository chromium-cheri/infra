// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package consoleserver

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"infra/fleetconsole/api/fleetconsolerpc"
	"infra/fleetconsole/internal/database"
	"infra/fleetconsole/internal/internalproto"
)

const maxPageSize int = 50

// buildListDevicesQuery builds a ListDevices query using given params.
func buildListDevicesQuery(ctx context.Context, pageToken string, pageSize int, filter string, orderBy string) (string, []interface{}, error) {
	// var queryArgs []interface{}
	query := `
		SELECT
			id,
			dut_id,
			device_type,
			device_state,
			labels
		FROM "Devices"`

	// if pageToken != "" {
	// decodedTime, err := database.DecodePageToken(ctx, pageToken)
	// if err != nil {
	// 	return "", queryArgs, fmt.Errorf("buildListDevicesQuery: %w", err)
	// }
	// filter = fmt.Sprintf("created_time > %s%s", decodedTime, func() string {
	// 	if filter == "" {
	// 		return "" // No additional filter provided
	// 	}
	// 	return " AND " + filter
	// }())
	// }

	queryFilter, filterArgs := database.BuildQueryFilter(ctx, filter)
	queryOrderBy, err := database.BuildQuerySort(ctx, orderBy)
	if err != nil {
		return "", nil, fmt.Errorf("issue with the query builder: %w", err)
	}

	query += queryFilter + queryOrderBy + fmt.Sprintf(`
		LIMIT $%d;`, len(filterArgs)+1)
	filterArgs = append(filterArgs, pageSize+1) // fetch one extra to check for 'next page'

	return query, filterArgs, nil
}

func upsertDeviceIntoDB(ctx context.Context, db *sql.DB, device *fleetconsolerpc.Device) error {
	result, err := db.ExecContext(ctx, `
		INSERT INTO "Devices" AS d
			(
				id,
				dut_id,
				device_type,
				device_state,
				labels
			)
		VALUES ($1, $2, $3, $4, $5);`,
		device.GetId(),
		device.GetDutId(),
		fleetconsolerpc.DeviceType(device.Type),
		fleetconsolerpc.DeviceState(device.State),
		device.GetDeviceSpec(),
	)
	if err != nil {
		logging.Errorf(ctx, "upsertDeviceToDB: failed to upsert Device %s: %s", device.Id, err)
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		logging.Errorf(ctx, "upsertDeviceToDB: error getting rows affected: %s", err)
	}

	logging.Debugf(ctx, "upsertDeviceToDB: Device %s upserted successfully (%d row affected)", device.GetId(), rowsAffected)
	return nil
}
func NewDBClient(ctx context.Context) (*database.Client, error) {
	dbConf := &database.DatabaseConfig{
		DBHost:           "127.0.0.1",
		DBPort:           "5432",
		DBName:           "fleet",
		DBUser:           "postgres",
		DBPasswordSecret: "password",
		ConnMaxLifetime:  time.Minute,
		MaxIdleConns:     50,
		MaxOpenConns:     50,
	}

	db, err := database.ConnectDB(ctx, dbConf)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "new db client: %s", err)
	}

	return &database.Client{Conn: db, Config: dbConf}, nil
}

// ListDevices lists devices provided via DeviceManager.
func (frontend *FleetConsoleFrontend) ListDevices(ctx context.Context, req *fleetconsolerpc.ListDevicesRequest) (*fleetconsolerpc.ListDevicesResponse, error) {
	dbClient, err := NewDBClient(ctx)
	// deviceManagerClient, err := frontend.deviceManagerClient(ctx)
	if err != nil {
		return nil, errors.Annotate(err, "list devices").Err()
	}

	afterDeviceID, err := pageTokenToDeviceID(ctx, req.PageToken)
	if err != nil {
		return nil, err
	}

	start := time.Now().UnixMilli()
	// d, err := deviceManagerClient.Leaser.ListDevices(ctx, &api.ListDevicesRequest{PageSize: 20000})
	query, args, err := buildListDevicesQuery(ctx, afterDeviceID, int(req.PageSize), req.Filter, req.OrderBy)
	logging.Infof(ctx, "Query: %s", query)
	if err != nil {
		return nil, fmt.Errorf("ListDevices buildListDevicesQuery: %w", err)
	}

	end := time.Now().UnixMilli()
	logging.Infof(ctx, "Query Build takes: %dms\n", time.Duration(end-start))

	start = time.Now().UnixMilli()
	logging.Debugf(ctx, "ListDevices: running query: %s", query)
	rows, err := dbClient.Conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("ListDevices: %w", err)
	}
	defer rows.Close()
	end = time.Now().UnixMilli()
	logging.Infof(ctx, "Running query takes: %dms\n", time.Duration(end-start))

	start = time.Now().UnixMilli()
	var results []*fleetconsolerpc.Device
	for rows.Next() {
		var (
			device      fleetconsolerpc.Device
			deviceType  string
			deviceState string
			labelsJSON  []byte
		)
		err := rows.Scan(
			&device.Id,
			&device.DutId,
			&deviceType,
			&deviceState,
			&labelsJSON,
		)

		if err != nil {
			return nil, fmt.Errorf("ListDevices: %w", err)
		}

		device.Type = fleetconsolerpc.DeviceType(fleetconsolerpc.DeviceType_value[deviceType])
		device.State = fleetconsolerpc.DeviceState(fleetconsolerpc.DeviceState_value[deviceState])
		err = json.Unmarshal(labelsJSON, &device.DeviceSpec)
		if err != nil {
			return nil, fmt.Errorf("ListDevices: %w", err)
		}

		results = append(results, &device)
	}

	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("ListDevices: %w", err)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ListDevices: %w", err)
	}
	end = time.Now().UnixMilli()
	logging.Infof(ctx, "Reading/Mapping rows takes: %dms\n", time.Duration(end-start))

	// start = time.Now().UnixMilli()
	// mappedDevices := devicemanagerclient.MapDevices(d.Devices)
	// end = time.Now().UnixMilli()
	// logging.Infof(ctx, "Mapping takes: %dms\n", time.Duration(end-start))

	// logging.Infof(ctx, "Number of devices we got: %d", len(mappedDevices))
	// // if err != nil {
	// // 	logging.Errorf(ctx, "ListDevices: cannot set up db client: %s", err)
	// // }
	// // upsertDevices(ctx, mappedDevices, dbClient)
	// logging.Infof(ctx, "The Filter: %s", req.Filter)
	// database.BuildQueryFilter(ctx, req.Filter)

	// start = time.Now().UnixMilli()
	// devicesFiltered, err := filtering.FilterDevices(mappedDevices, req.Filter)
	// end = time.Now().UnixMilli()
	// logging.Infof(ctx, "Filtering takes: %dms\n", time.Duration(end-start))

	// if err != nil {
	// 	return nil, err
	// }

	// start = time.Now().UnixMilli()
	// devices, err := sorting.SortDevices(devicesFiltered, req.OrderBy)
	// logging.Infof(ctx, "Sort expression: %s", req.OrderBy)
	// end = time.Now().UnixMilli()
	// logging.Infof(ctx, "Sorting takes: %dms\n", time.Duration(end-start))

	// if err != nil {
	// 	return nil, err
	// }

	// pageSize := maxPageSize
	// if req.PageSize != 0 {
	// 	pageSize = min(int(req.PageSize), maxPageSize)
	// }

	// devicesPage, err := getPage(devices, afterDeviceID, pageSize)

	// if err != nil {
	// 	return nil, err
	// }

	// nextPageToken := ""
	// if len(devicesPage) > 0 && devicesPage[len(devicesPage)-1].Id != devices[len(devices)-1].Id { // not reached the end of the collection yet
	// 	deviceID := devicesPage[len(devicesPage)-1].Id
	// 	nextPageToken, err = deviceIDToPageToken(ctx, deviceID)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// }

	return &fleetconsolerpc.ListDevicesResponse{
		Devices:       results,
		NextPageToken: "",
	}, nil
}

func upsertDevices(ctx context.Context, mappedDevices []*fleetconsolerpc.Device, dbClient *database.Client) {
	upsertedDevices := 0
	for _, device := range mappedDevices {
		err := upsertDeviceIntoDB(ctx, dbClient.Conn, device)
		if err != nil {
			logging.Errorf(ctx, "Failed to upsert Device %s dut_id %s: %s", device.GetId(), device.GetDutId(), err)
			continue
		}
		upsertedDevices++
	}
	logging.Infof(ctx, "Number of upserted devices: %d", upsertedDevices)
}

func pageTokenToDeviceID(ctx context.Context, pageToken string) (string, error) {
	encodedProto, err := base64.RawURLEncoding.DecodeString(pageToken)
	if err != nil {
		return "", errors.Annotate(err, "invalid page token").Err()
	}

	var tokenProto internalproto.ListDevicesPaginationToken
	if err := proto.Unmarshal(encodedProto, &tokenProto); err != nil {
		return "", errors.Annotate(err, "invalid page token").Err()
	}

	return tokenProto.GetToken(), nil
}

func deviceIDToPageToken(ctx context.Context, pageToken string) (string, error) {
	nextPageToken, err := proto.Marshal(&internalproto.ListDevicesPaginationToken{
		Token: pageToken,
	})

	if err != nil {
		return "", errors.Annotate(err, "failed to encrypt page token").Err()
	}

	return base64.RawURLEncoding.EncodeToString(nextPageToken), nil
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
