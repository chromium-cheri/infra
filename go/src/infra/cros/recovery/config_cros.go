// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

import (
	"io"
	"strings"
)

// CrosRepairConfig provides config for repair cros setup in the lab task.
func CrosRepairConfig() io.Reader {
	return strings.NewReader(`
	{
		"plan_names":[
			"servo",
			"cros",
			"chameleon",
			"bluetooth_peer",
			"close"
		],
		"plans": {
			"servo":{
				` + servoRepairPlanBody + `
				,"allow_fail": true
			},
			"cros":{
				` + crosRepairPlanBody + `
			},
			"chameleon":{
				` + chameleonPlanBody + `
				,"allow_fail": true
			},
			"bluetooth_peer":{
				` + btpeerRepairPlanBody + `
				,"allow_fail": true
			},
			"close":{
				` + crosClosePlanBody + `
				,"allow_fail": true
			}
		}
	}`)
}

// CrosDeployConfig provides config for deploy cros setup in the lab task.
func CrosDeployConfig() io.Reader {
	return strings.NewReader(`
	{
		"plan_names":[
			"servo",
			"cros",
			"chameleon",
			"bluetooth_peer",
			"close"
		],
		"plans": {
			"servo":{
				` + servoRepairPlanBody + `
				,"allow_fail": true
			},
			"cros":{
				` + crosDeployPlanBody + `
			},
			"chameleon":{
				` + chameleonPlanBody + `
				,"allow_fail": true
			},
			"bluetooth_peer":{
				` + btpeerRepairPlanBody + `
				,"allow_fail": true
			},
			"close":{
				` + crosClosePlanBody + `
				,"allow_fail": true
			}
		}
	}`)
}

// crosClosePlanBody provides plan to close cros repair/deploy tasks.
const crosClosePlanBody = `
"critical_actions": [
],
"actions": {
}
`
