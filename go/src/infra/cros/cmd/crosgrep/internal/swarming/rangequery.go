// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import "fmt"

// This is the pattern for a query that grabs a number of rows corresponding
// to swarming tasks out of bigquery.
//
// Free vars in order: [
//   1: %d epoch_time_start,
//   2: %d epoch_time_end,
//   3: %d build_bucket_safety_margin_seconds,
//   4: %d limit,
//   5: %s model,
// ]
//
// Note that the interval is closed at the beginning and open at the end
//
// Sample query for [1621881767, 1621881769, "FAKE-MODEL", 1234]:
//
//
// SELECT
//   TRS.bot.bot_id,
//   BUILDS.id AS bbid,
//   TRS.task_id,
//   UNIX_SECONDS(TRS.end_time),
//   (SELECT ARRAY_TO_STRING(values, ",") FROM TRS.bot.dimensions WHERE key = "label-model" LIMIT 1)
//     AS model,
// FROM `chromeos-swarming`.swarming.task_results_summary AS TRS
//   FULL OUTER JOIN
//     `cr-buildbucket.chromeos.builds` AS BUILDS
//     ON TRS.task_id = BUILDS.infra.swarming.task_id
// WHERE
//   REGEXP_CONTAINS(TRS.bot.bot_id, r'^(?i)crossk[-]')
//   AND 1621881767 <= UNIX_SECONDS(TRS.end_time)
//   AND 1621881769  > UNIX_SECONDS(TRS.end_time)
//   AND (
//     (MODEL = '') OR
//     (
//       SELECT SUM(IF("FAKE-MODEL" IN UNNEST(values), 1, 0))
//       FROM TRS.bot.dimensions
//       WHERE key = 'label-model'
//       LIMIT 1
//     ) > 0
//  )
// LIMIT 1234

const listSwarmingTasksWithModelInRangePattern = "" +
	"SELECT\n" +
	"  TRS.bot.bot_id,\n" +
	"  BUILDS.id AS bbid,\n" +
	"  TRS.task_id,\n" +
	"  UNIX_SECONDS(TRS.end_time),\n" +
	"  (SELECT ARRAY_TO_STRING(values, ',') FROM TRS.bot.dimensions WHERE key = 'label-model' LIMIT 1) AS model,\n" +
	"FROM `chromeos-swarming`.swarming.task_results_summary AS TRS\n" +
	"FULL OUTER JOIN\n" +
	"  `cr-buildbucket.chromeos.builds` AS BUILDS\n" +
	"  ON TRS.task_id = BUILDS.infra.swarming.task_id\n" +
	"WHERE\n" +
	"  REGEXP_CONTAINS(TRS.bot.bot_id, r'^(?i)crossk[-]')\n" +
	"  AND %[1]d <= UNIX_SECONDS(TRS.end_time)\n" +
	"  AND %[2]d  > UNIX_SECONDS(TRS.end_time)\n" +
	"  AND %[1]d <= UNIX_SECONDS(BUILDS.end_time) + %[3]d\n" +
	"  AND %[2]d  > UNIX_SECONDS(BUILDS.end_time) - %[3]d\n" +
	"  AND (\n" +
	"    (MODEL = '') OR\n" +
	"    (" +
	"      SELECT SUM(IF(%[5]q IN UNNEST(values), 1, 0))\n" +
	"      FROM TRS.bot.dimensions\n" +
	"      WHERE key = 'label-model'\n" +
	"      LIMIT 1\n" +
	"    ) > 0" +
	"  )" +
	"LIMIT %[4]d\n" +
	""

// FormatListSwarmingTasksWithModelInRange is a wrapper around Sprintf that enforces types.
func formatListSwarmingTasksWithModelInRange(start int64, stop int64, model string, limit int) string {
	return fmt.Sprintf(
		listSwarmingTasksWithModelInRangePattern,
		start,
		stop,
		buildBucketSafetyMarginSeconds,
		limit,
		model,
	)
}
