// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"math"
	"strconv"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/fleetconsole/api/fleetconsolerpc"
	androidrepairmetricsdb "go.chromium.org/infra/fleetconsole/internal/database/android_repair_metrics_db"
	"go.chromium.org/infra/fleetconsole/internal/database/queryutils"
)

func updateAndroidRepairMetricsTable(
	ctx context.Context,
	tx *sql.Tx,
	runTargetLabNameHostGroup runTargetsLabNamesHostGroups,
	priority fleetconsolerpc.RepairMetric_Priority, minimumRepairs int, devicesOffline int, totalDevices int,
) error {
	q, err := queryutils.NewInsertBuilder(androidrepairmetricsdb.AndroidRepairMetricsTable).
		AllColumns().
		Values(
			priority.String(),
			runTargetLabNameHostGroup.labName,
			runTargetLabNameHostGroup.hostGroup,
			runTargetLabNameHostGroup.runTarget,
			strconv.Itoa(minimumRepairs),
			strconv.Itoa(devicesOffline),
			strconv.Itoa(totalDevices),
		).
		OnConflict(
			queryutils.ConflictOn(
				androidrepairmetricsdb.LabName,
				androidrepairmetricsdb.HostGroup,
				androidrepairmetricsdb.RunTarget,
			).Replace(androidrepairmetricsdb.AndroidRepairMetricsTable.Columns...),
		).Build()
	if err != nil {
		return errors.Annotate(err, "failed to build query").Err()
	}

	_, err = tx.ExecContext(ctx, q.Statement, q.Parameters...)

	if err != nil {
		return errors.Annotate(err, "failed to update android repair metrics").Err()
	}

	return nil
}

func calculateSlo(ctx context.Context, tx *sql.Tx, runTargetLabNameHostGroup runTargetsLabNamesHostGroups) (fleetconsolerpc.RepairMetric_Priority, int, int, int) {
	var gone, fastboot, unavailable, available, allocated, offline, total float64
	err := tx.QueryRowContext(ctx, `
		SELECT
			count(CASE WHEN LOWER(state) IN ('gone', 'offline') THEN 1 END),
			count(CASE WHEN LOWER(state) IN ('fastboot') THEN 1 END),
			count(CASE WHEN LOWER(state) IN ('unavailable', 'unknown') THEN 1 END),
			count(CASE WHEN LOWER(state) IN ('available', 'idle', 'online') THEN 1 END),
			count(CASE WHEN LOWER(state) IN ('allocated', 'allocated', 'busy') THEN 1 END),
			count(CASE WHEN LOWER(state) IN ('offline', 'gone', 'missing') THEN 1 END),
			count(*)
		FROM android_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3
		`,
		runTargetLabNameHostGroup.labName, runTargetLabNameHostGroup.hostGroup, runTargetLabNameHostGroup.runTarget,
	).Scan(&gone, &fastboot, &unavailable, &available, &allocated, &offline, &total)
	if err != nil {
		logging.Warningf(ctx, "failed to get android devices: %v", err)
		return fleetconsolerpc.RepairMetric_MISSING_DATA, -1, -1, -1
	}

	var maxDevicesAllocated float64
	err = tx.QueryRowContext(ctx, `
		SELECT MAX(max_devices_allocated)
		FROM android_daily_max_devices
		WHERE
			lab_name = $1 AND
			host_group = $2 AND
			run_target = $3 AND
			period_start >= NOW() - INTERVAL '14 days'
		`,
		runTargetLabNameHostGroup.labName, runTargetLabNameHostGroup.hostGroup, runTargetLabNameHostGroup.runTarget,
	).Scan(&maxDevicesAllocated)
	if err != nil {
		logging.Warningf(ctx, "failed to get 14 days android_daily_max_devices: %v", err)
		return fleetconsolerpc.RepairMetric_MISSING_DATA, -1, -1, -1
	}

	var priority fleetconsolerpc.RepairMetric_Priority
	if offline/total >= 0.1 && offline/total+allocated/total >= 0.8 {
		priority = fleetconsolerpc.RepairMetric_BREACHED
	} else if offline/total >= 0.1 && offline/total+maxDevicesAllocated/total >= 0.8 {
		priority = fleetconsolerpc.RepairMetric_BREACHED
	} else if offline/total > 0.1 {
		priority = fleetconsolerpc.RepairMetric_WATCH
	} else if offline/total == 1 && maxDevicesAllocated/total < 0.2 {
		priority = fleetconsolerpc.RepairMetric_DEVICES_REMOVED
	} else {
		priority = fleetconsolerpc.RepairMetric_NICE
	}

	minimumRepairs := 0
	if (offline/total-0.08)*total < 0 {
		minimumRepairs = int(math.Ceil((offline/total - 0.08) * total))

	}

	return priority, minimumRepairs, int(offline), int(total)
}
