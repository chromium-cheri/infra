// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package crosgrep

// listAllSwarmingTasks lists all the swarming tasks.
const listAllSwarmingTasks = `
SELECT task_id,
FROM ` + "`" + `chromeos-swarming` + "`" + `.swarming.task_results_summary
WHERE REGEXP_CONTAINS(bot.bot_id, r"^(?i)crossk[-]")
LIMIT 1000
`
