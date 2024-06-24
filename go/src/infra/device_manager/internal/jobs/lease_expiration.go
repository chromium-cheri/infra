// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package jobs

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/logging"

	"infra/device_manager/internal/controller"
	"infra/device_manager/internal/database"
	"infra/device_manager/internal/external"
	"infra/device_manager/internal/frontend"
	"infra/device_manager/internal/model"
	"infra/libs/fleet/device"
	ufsUtil "infra/unifiedfleet/app/util"
)

// ExpiryOpts struct holds configuration options for the expiry job
type ExpiryOpts struct {
	ExpiryWorkersN  *int
	ExpiryBatchSize *int
}

// ExpireLeases ends all expired Leases and release the corresponding Devices.
// First, it gets all the expired leases. In batches, it sends the leases to a
// worker, which updates the leases with released_time and sets the Devices to
// available.
func ExpireLeases(ctx context.Context, serviceClients frontend.ServiceClients, opts *ExpiryOpts) error {
	// Use current time as a optimistic lock.
	lockTime := time.Now()
	expiredLeases, err := getAllExpiredLeases(ctx, serviceClients, lockTime)
	if err != nil {
		return err
	}
	logging.Debugf(ctx, "ExpireLeases: found %d expired leases", len(expiredLeases))

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(*opts.ExpiryWorkersN)

	// loop through all expired leases and release the Devices
	for i := 0; i < len(expiredLeases); i += *opts.ExpiryBatchSize {
		end := i + *opts.ExpiryBatchSize
		if end > len(expiredLeases) {
			end = len(expiredLeases)
		}

		batch := expiredLeases[i:end]
		g.Go(func() error {
			i := i
			return releaseDeviceWorker(ctx, serviceClients.DBClient.Conn, batch, i, lockTime)
		})
	}
	return g.Wait()
}

// getAllExpiredLeases retrieves all expired leases from db
func getAllExpiredLeases(ctx context.Context, serviceClients frontend.ServiceClients, lockTime time.Time) ([]model.DeviceLeaseRecord, error) {
	logging.Debugf(ctx, "ExpireLeases: getting leases expired before %v", lockTime)

	var (
		leases        []model.DeviceLeaseRecord
		leasesBatch   []model.DeviceLeaseRecord
		nextPageToken database.PageToken
		err           error
	)

	filter := fmt.Sprintf("expiration_time <= %s AND released_time IS NULL", lockTime.Format(time.RFC3339Nano))
	for {
		leasesBatch, nextPageToken, err = model.ListLeases(ctx, serviceClients.DBClient.Conn, nextPageToken, 1, filter)
		if err != nil {
			return nil, err
		}
		logging.Debugf(ctx, "ExpireLeases: next page token: %s", nextPageToken)

		leases = append(leases, leasesBatch...)
		if nextPageToken == "" {
			break
		}
	}
	return leases, nil
}

// releaseDeviceWorker releases a list of expired leases and their corresponding
// Devices.
func releaseDeviceWorker(ctx context.Context, db *sql.DB, leases []model.DeviceLeaseRecord, batchN int, lockTime time.Time) error {
	var (
		deviceIDs = make([]string, len(leases))
		leaseIDs  = make([]string, len(leases))
	)

	for i, l := range leases {
		deviceIDs[i] = l.DeviceID
		leaseIDs[i] = l.ID
	}

	logging.Debugf(ctx, "All Devices to be released: %v", deviceIDs)
	logging.Debugf(ctx, "All leases to be released: %v", leaseIDs)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		logging.Errorf(ctx, "failed to start database transaction")
		return err
	}

	// Mark all leases as released.
	err = bulkReleaseLeases(ctx, tx, leaseIDs, lockTime)
	if err != nil {
		return err
	}

	// Try to pull dimensions from Device. Mark as inactive if not found.
	updatedDevices, err := constructUpdatedDevices(ctx, tx, deviceIDs)
	if err != nil {
		return err
	}

	// bulk update and release Devices.
	err = bulkReleaseDevices(ctx, tx, updatedDevices, batchN)
	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		logging.Errorf(ctx, err.Error())
		return err
	}
	return nil
}

// bulkReleaseLeases marks leases as released.
func bulkReleaseLeases(ctx context.Context, tx *sql.Tx, leaseIDs []string, lockTime time.Time) error {
	leaseIDsStr := "'" + strings.Join(leaseIDs, "' , '") + "'"
	releaseLeaseQuery := `
		UPDATE "DeviceLeaseRecords"
		SET
			released_time = $1,
			last_updated_time = $1
		WHERE
			id IN (%s) AND
			last_updated_time < $2`
	releaseLeaseQuery = fmt.Sprintf(releaseLeaseQuery, leaseIDsStr)
	_, err := tx.QueryContext(ctx, releaseLeaseQuery, time.Now(), lockTime)
	if err != nil {
		logging.Errorf(ctx, "failed to mark leases as released with query %s: %v", releaseLeaseQuery, err)
		return err
	}
	return nil
}

// constructUpdatedDevices constructs Devices using updated information.
func constructUpdatedDevices(ctx context.Context, tx *sql.Tx, deviceIDs []string) ([]model.Device, error) {
	ctx = external.SetupContext(ctx, ufsUtil.OSNamespace)
	client, err := external.NewUFSClient(ctx, external.UFSServiceURI)
	if err != nil {
		logging.Errorf(ctx, "failed to get UFS client: %s", err)
		return nil, err
	}

	reportFunc := func(e error) { logging.Debugf(ctx, "sanitize dimensions: %s\n", e) }
	updatedDevices := make([]model.Device, len(deviceIDs))

	// TODO: parallelize getting dims from UFS
	for i, id := range deviceIDs {
		d := model.Device{
			ID:          id,
			DeviceState: "DEVICE_STATE_AVAILABLE",
			IsActive:    true,
			// Use current time to act as a lock.
			LastUpdatedTime: time.Now(),
		}
		dims, err := device.GetOSResourceDims(ctx, client, reportFunc, id)
		if err != nil {
			switch status.Code(err) {
			case codes.NotFound:
				d.IsActive = false
			default:
				logging.Errorf(ctx, "failed to get dims for %s: %s", id, err)
			}
		}

		if dims != nil {
			d.SchedulableLabels = controller.SwarmingDimsToLabels(ctx, dims)
		}
		updatedDevices[i] = d
	}
	return updatedDevices, nil
}

// bulkReleaseDevices releases a list of Devices in bulk
func bulkReleaseDevices(ctx context.Context, tx *sql.Tx, updatedDevices []model.Device, batchN int) error {
	var (
		createQuery = `
			CREATE TEMPORARY TABLE temp_devices_%d (
				id VARCHAR PRIMARY KEY,
				device_state VARCHAR,
				is_active BOOL,
				schedulable_labels JSONB,
				last_updated_time TIMESTAMP WITHOUT TIME ZONE
			) ON COMMIT DROP;`
		insertStmt = `
			INSERT INTO temp_devices_%d (
				id,
				device_state,
				is_active,
				schedulable_labels,
				last_updated_time
			) VALUES %s;`
		updateQuery = `
			UPDATE "Devices" d
			SET
				device_state = td.device_state,
				is_active = td.is_active,
				schedulable_labels = td.schedulable_labels,
				last_updated_time = td.last_updated_time
			FROM temp_devices_%d td
			WHERE d.id = td.id AND
				d.last_updated_time < td.last_updated_time;`
	)

	// Create temporary table.
	_, err := tx.ExecContext(ctx, fmt.Sprintf(createQuery, batchN))
	if err != nil {
		logging.Errorf(ctx, "error creating temp table: %w", err)
		return err
	}

	// Populate temporary table.
	valueStrings := []string{}
	valueArgs := []interface{}{}
	for _, device := range updatedDevices {
		valueStrings = append(
			valueStrings,
			fmt.Sprintf("($%d, $%d, $%d, $%d, $%d)", len(valueArgs)+1, len(valueArgs)+2, len(valueArgs)+3, len(valueArgs)+4, len(valueArgs)+5),
		)
		valueArgs = append(
			valueArgs,
			device.ID,
			device.DeviceState,
			device.IsActive,
			device.SchedulableLabels,
			device.LastUpdatedTime,
		)
	}

	stmt := fmt.Sprintf(insertStmt, batchN, strings.Join(valueStrings, ","))
	logging.Debugf(ctx, "Insert statement: %s", stmt)
	res, err := tx.ExecContext(ctx, stmt, valueArgs...)
	if err != nil {
		logging.Errorf(ctx, "error inserting batch into temp table: %w", err)
		return err
	}

	n, err := res.RowsAffected()
	if err != nil {
		logging.Errorf(ctx, err.Error())
	}
	logging.Debugf(ctx, "Inserted %d rows in temp Devices table (batch %d)", n, batchN)

	// Perform the bulk update and mark Devices as available.
	res, err = tx.ExecContext(ctx, fmt.Sprintf(updateQuery, batchN))
	if err != nil {
		logging.Errorf(ctx, "error updating Devices table: %w", err)
		return err
	}

	n, err = res.RowsAffected()
	if err != nil {
		logging.Errorf(ctx, err.Error())
	}
	logging.Debugf(ctx, "Batch updated %d rows in Devices table (batch %d)", n, batchN)
	return nil
}
