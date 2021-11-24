// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

import (
	"io"
	"strings"
)

// DefaultConfig provides default config for recovery engine.
// Plan is planing to be deprecated with new flow.
func DefaultConfig() io.Reader {
	return strings.NewReader(`
	{
		"plans":{
			"labstation_repair":{
				` + labstationRepairPlanBody + `
			},
			"servo_repair":{
				` + servoRepairPlanBody + `
				,"allow_fail": true
			},
			"chameleon_repair":{
				` + chameleonPlanBody + `
				,"allow_fail": true
			},
			"bluetooth_peer_repair":{
				` + btpeerRepairPlanBody + `
				,"allow_fail": true
			},
			"cros_repair":{
				` + crosRepairPlanBody + `
			},
			"labstation_deploy":{
				` + labstationDeployPlanBody + `
			},
			"cros_deploy":{
				` + crosDeployPlanBody + `
			}
		}
	}`)
}
