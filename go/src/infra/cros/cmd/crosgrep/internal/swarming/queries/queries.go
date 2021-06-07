// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queries

import (
	"errors"
	"time"

	"infra/cros/cmd/crosgrep/internal/swarming/query"
)

// DefaultOffsetFromPresent is the amount of time that we look into the past
// for a possible task by default.
// We set it to ten days in seconds.
const defaultOffsetFromPresent = -10 * 24 * 3600

// GetCurrentTime gets the current time, but is exposed as a global variable so
// that tests or other things can replace with a custom time function.
var getCurrentTime = time.Now

// BrokenByParams are all the parameters necessary to determine which task broke a DUT when
type BrokenByParams struct {
	BotID     string
	StartTime int64
	EndTime   int64
}

// Normalize takes the parameters for BrokenBy, validates them, and provides default values.
func (p *BrokenByParams) Normalize() error {
	if p.BotID == "" {
		return errors.New("Normalize: BrokenBy requires non-empty BotID")
	}
	if p.StartTime == 0 {
		p.StartTime = getCurrentTime().Unix() - 3600
	}
	if p.EndTime == 0 {
		p.EndTime = getCurrentTime().Unix() + 1
	}
	return nil
}

// MakeBrokenBy is a fixed query that finds the last successful task to execute on a given host.
var MakeBrokenBy = query.NewQueryMaker(
	"brokenBy",
	`
SELECT
  TRS.bot.bot_id,
  BUILDS.id AS bbid,
  TRS.task_id,
  UNIX_SECONDS(TRS.end_time),
  (SELECT ARRAY_TO_STRING(values, ",") FROM TRS.bot.dimensions WHERE key = "label-model" LIMIT 1)
    AS model,
FROM {{$tick}}chromeos-swarming.swarming.task_results_summary{{$tick}} AS TRS
  LEFT OUTER JOIN
    {{$tick}}cr-buildbucket.chromeos.builds{{$tick}} AS BUILDS
    ON TRS.task_id = BUILDS.infra.swarming.task_id
WHERE
  REGEXP_CONTAINS(TRS.bot.bot_id, r'^(?i)crossk[-]')
  AND TRS.exit_code = 0
  AND {{.BotID | printf "%q"}} = TRS.bot.bot_id
  AND {{.StartTime | printf "%d"}} <= UNIX_SECONDS(TRS.end_time)
  AND {{.EndTime | printf "%d"}}  > UNIX_SECONDS(TRS.end_time)
  AND {{.StartTime | printf "%d"}} <= UNIX_SECONDS(BUILDS.end_time) + 15000
  AND {{.EndTime | printf "%d"}}  > UNIX_SECONDS(BUILDS.end_time) - 15000
ORDER BY TRS.end_time DESC
LIMIT 1
`,
)

// BuildBucketSafetyMarginSeconds is the number of seconds to back off.
// In our queries, the time range applies to the end_time of the swarming task and
// not the buildbucket task. Therefore, in order to make sure that we don't miss
// any entries for buildbucket associated with swarming records, we use a fixed
// "margin of error". For details, see the example queries.
//
// This constant exists to guard against potential data discrepancies in buildbucket
// data. The reason that this constant exists at all is so that we can still filter
// the buildbucket table before joining it with the swarming results table, which
// improves the speed of the query.
//
// This constant ensures that we pick up buildbucket records corresponding to entries
// that ended after the end of the window and began before the start of the window.
// This is necessary because the filter time applies to the swarming task time alone,
// so we need to make sure that we look at a big enough range of buildbucket tasks to
// ensure that we always find the buildbucket task associated with a swarming task.
const buildBucketSafetyMarginSeconds = 15000

// TasksQueryParams are all the params necessary to construct a task query
type TasksQueryParams struct {
	Model                   string
	StartTime               int64
	EndTime                 int64
	Limit                   int
	BuildBucketSafetyMargin int64
}

// Normalize takes a TasksQueryParams and supplies default values.
func (p *TasksQueryParams) Normalize() error {
	// P.Model may be empty or non-empty. A non-empty model means that all
	// models are permitted.
	if p.StartTime == 0 {
		p.StartTime = time.Now().Unix() - 3600
	}
	if p.EndTime == 0 {
		p.EndTime = time.Now().Unix() + 1
	}
	if p.Limit == 0 {
		p.Limit = 10000
	}
	if p.BuildBucketSafetyMargin == 0 {
		p.BuildBucketSafetyMargin = 15000
	}
	return nil
}

// MakeTasksQuery is a query factory based on a SQL template that extracts information about swarming tasks
// and their corresponding buildbucket tasks.
var MakeTasksQuery = query.NewQueryMaker(
	"tasksQuery",
	`
SELECT
  TRS.bot.bot_id,
  BUILDS.id AS bbid,
  JSON_EXTRACT_SCALAR(BUILDS.output.properties, r"$.compressed_result") AS bb_output_properties,
  TRS.task_id,
  UNIX_SECONDS(TRS.end_time) AS end_time,
  (SELECT ARRAY_TO_STRING(values, ",") FROM TRS.bot.dimensions WHERE key = "label-model" LIMIT 1)
    AS model,
FROM {{$tick}}chromeos-swarming.swarming.task_results_summary{{$tick}} AS TRS
  LEFT OUTER JOIN
    {{$tick}}cr-buildbucket.chromeos.builds{{$tick}} AS BUILDS
    ON TRS.task_id = BUILDS.infra.swarming.task_id
WHERE
  REGEXP_CONTAINS(TRS.bot.bot_id, r'^(?i)crossk[-]')
  AND {{.StartTime | printf "%d"}} <= UNIX_SECONDS(TRS.end_time)
  AND {{.EndTime | printf "%d"}}  > UNIX_SECONDS(TRS.end_time)
  AND {{.StartTime | printf "%d"}} <= UNIX_SECONDS(BUILDS.end_time) + 15000
  AND {{.EndTime | printf "%d"}}  > UNIX_SECONDS(BUILDS.end_time) - 15000
  AND (
    ({{.Model | printf "%q"}} = '') OR
    (
      SELECT SUM(IF({{.Model | printf "%q"}} IN UNNEST(values), 1, 0))
      FROM TRS.bot.dimensions
      WHERE key = 'label-model'
      LIMIT 1
    ) > 0
 )
LIMIT {{.Limit | printf "%d"}}
`,
)
