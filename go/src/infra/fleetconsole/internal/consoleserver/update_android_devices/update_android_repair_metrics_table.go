// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package updateandroiddevices

import (
	"context"
	"database/sql"
	"fmt"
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

	qBuilder, err := queryutils.NewQueryBuilder(androidrepairmetricsdb.AndroidDevicesTable).
		WithCustomSelectClause(
			queryutils.CountIf("LOWER(state)", &gone).In("gone", "offline"),
			queryutils.CountIf("LOWER(state)", &fastboot).In("fastboot"),
			queryutils.CountIf("LOWER(state)", &unavailable).In("unavailable", "unknown"),
			queryutils.CountIf("LOWER(state)", &available).In("available", "idle", "online"),
			queryutils.CountIf("LOWER(state)", &allocated).In("allocated", "busy"),
			queryutils.CountIf("LOWER(state)", &offline).In("offline", "gone", "missing"),
			queryutils.CountAll(&total),
		).
		WithWhereClause(fmt.Sprintf(`lab_name = "%s" host_group = "%s" run_target = "%s"`,
			runTargetLabNameHostGroup.labName,
			runTargetLabNameHostGroup.hostGroup,
			runTargetLabNameHostGroup.runTarget,
		), nil)
	if err != nil {
		logging.Warningf(ctx, "failed to build query, the filters are wrong: %v", err)
		return fleetconsolerpc.RepairMetric_MISSING_DATA, -1, -1, -1
	}

	q, err := qBuilder.Build(nil)
	if err != nil {
		logging.Warningf(ctx, "failed to build query: %v", err)
		return fleetconsolerpc.RepairMetric_MISSING_DATA, -1, -1, -1
	}

	err = tx.QueryRowContext(ctx, q.Statement, q.Parameters...).
		Scan(&gone, &fastboot, &unavailable, &available, &allocated, &offline, &total)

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

	// Minimum number of repairs to have 8% of devices not offline
	minimumRepairs := int(math.Ceil((offline/total - 0.08) * total))
	if minimumRepairs < 0 {
		minimumRepairs = 0
	}

	return priority, minimumRepairs, int(offline), int(total)
}
