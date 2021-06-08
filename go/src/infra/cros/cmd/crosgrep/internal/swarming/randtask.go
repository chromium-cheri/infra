// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package swarming

// TmplRandTaskQuery is a query that selects a random task from the past hour.
var TmplRandTaskQuery = templateOrPanic(
	"tasksQuery",
	tmplPreamble+
		`
SELECT
  TRS.task_id AS task_id,
  TRS.request.name AS name,
  TRS.exit_code AS exit_code,
FROM {{$tick}}chromeos-swarming.swarming.task_results_summary{{$tick}} AS TRS
  WHERE {{.StartTime | printf "%d"}} <= UNIX_SECONDS(TRS.end_time)
  AND {{.EndTime | printf "%d"}}  > UNIX_SECONDS(TRS.end_time)
ORDER BY RAND()
LIMIT 1
`,
)
