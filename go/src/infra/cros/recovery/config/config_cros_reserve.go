// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

func crosReservePlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			//			"dut_state_repair_failed",
			//			"Device is SSHable",
			"dut_state_reserved",
			//			"dut_state_ready",
		},
		//		Actions: crosRepairActions(),
	}
}
