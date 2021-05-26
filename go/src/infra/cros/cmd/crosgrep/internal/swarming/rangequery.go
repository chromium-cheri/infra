// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

import "fmt"

// buildBucketSafetyMarginSeconds is the number of seconds to back off.
// In our queries, the time range applies to the end_time of the swarming task and
// not the buildbucket task. Therefore, in order to make sure that we don't miss
// any entries for buildbucket associated with swarming records, we use a fixed
// "margin of error". For details, see the example queries.
//
// This constant exists to guard against potential data discrepancies in buildbucket
// data. The reason that this constant exists at all is so that we can still filter
// the buildbucket table before joining it with the swarming results table, which
// improves the speed of the query.
const buildBucketSafetyMarginSeconds = 15000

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
// Sample query for [1621881767, 1621881769, 15000, 1234, "FAKE-MODEL"]:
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
//   LEFT OUTER JOIN
//     `cr-buildbucket.chromeos.builds` AS BUILDS
//     ON TRS.task_id = BUILDS.infra.swarming.task_id
// WHERE
//   REGEXP_CONTAINS(TRS.bot.bot_id, r'^(?i)crossk[-]')
//   AND 1621881767 <= UNIX_SECONDS(TRS.end_time)
//   AND 1621881769  > UNIX_SECONDS(TRS.end_time)
//   AND 1621881767 <= UNIX_SECONDS(BUILDS.end_time) + 15000
//   AND 1621881769  > UNIX_SECONDS(BUILDS.end_time) - 15000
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
	"LEFT OUTER JOIN\n" +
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
