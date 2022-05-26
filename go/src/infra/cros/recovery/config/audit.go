// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

//
func CrosAuditRPMConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			// First, ensure that the servo is in a good state.
			PlanServo: setAllowFail(servoRepairPlan(), true),
			// First thing: set the DUT state to needs_repair
			PlanCrOS: {
				CriticalActions: []string{
					"Set state: repair_failed",
					"Device is SSHable",
					"Verify RPM config (without battery)",
					"Verify RPM config with battery",
				},
				Actions:   crosRepairActions(),
				AllowFail: false,
			},
			PlanClosing: {},
		},
	}
}
