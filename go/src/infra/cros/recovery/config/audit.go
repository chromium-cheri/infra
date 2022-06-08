// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// CrosAuditRPMConfig is only for ChromeOS DUTs.
// CrosAuditRPMConfig audits the RPM information.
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
					// We defensively set the state to repair failed before every task so that we force
					// a repair once the audit task is complete.
					"Set state: repair_failed",
					"Device is SSHable",
					"Verify RPM config (without battery)",
					"Verify RPM config with battery",
				},
				Actions:   crosRepairActions(),
				AllowFail: false,
			},
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}

// CrosAuditUSBConfig audits the USB storage for a servo associated with a ChromeOS DUT.
func CrosAuditUSBConfig() *Configuration {
	// In order to audit a servo USB, we will start by repairing the servo, and then
	// add detecting the USB drive and auditing the USB drive as additional required steps.
	servoPlan := servoRepairPlan()
	servoPlan.CriticalActions = []string{
		"Set state: repair_failed",
		// Check for an SSHable device. In the future we will initiate the badblocks check
		// from the device itself and not from the labstation.
		"Device is SSHable",
		"Verify that USB drive is detectable",
		"Audit of USB drive",
	}
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:   setAllowFail(servoPlan, true),
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}

// CrosAuditStorageConfig audits the internal storage for a ChromeOS DUT.
func CrosAuditStorageConfig() *Configuration {
	// In order to audit a servo USB, we will start by repairing the servo, and then
	// add detecting the USB drive and auditing the USB drive as additional required steps.
	servoPlan := servoRepairPlan()
	servoPlan.CriticalActions = append(
		servoPlan.CriticalActions,
		"Verify that USB drive is detectable",
	)
	crosPlan := crosRepairPlan()
	crosPlan.CriticalActions = append(
		crosPlan.CriticalActions,
		"Audit storage (SMART only)",
	)
	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanServo:   servoPlan,
			PlanCrOS:    crosPlan,
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}
