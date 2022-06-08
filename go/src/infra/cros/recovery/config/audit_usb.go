// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// CrosAuditUSBConfig audits the USB storage for a servo associated with a ChromeOS DUT.
func CrosAuditUSBConfig() *Configuration {
	// In order to audit a servo USB, we will start by repairing the servo, and then
	// add detecting the USB drive and auditing the USB drive as additional required steps.

	// TODO(gregorynisbet): Make the servo plan critical.
	servoPlan := servoRepairPlan()
	servoPlan.CriticalActions = []string{
		// Check for an SSHable device. In the future we will initiate the badblocks check
		// from the device itself and not from the labstation.
		"Device is SSHable",
	}

	crosPlan := &Plan{
		CriticalActions: []string{
			// We defensively set the state to needs repair before every task so that we force
			// a repair once the audit task is complete.
			"Set state: needs_repair",
			"Device is SSHable",
			// TODO(gregorynisbet): Add dependencies of "Audit of USB drive" to make the logs
			//                      friendlier.
			"Strict audit of USB drive",
		},
		Actions:   crosStrictAuditActions(crosRepairActions()),
		AllowFail: false,
	}

	return &Configuration{
		PlanNames: []string{
			PlanServo,
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanCrOS:  setAllowFail(crosPlan, false),
			PlanServo: setAllowFail(servoPlan, false),
			// The closing plan attempts to clean up the state of the USB drive, which was disturbed
			// during the audit task. Cleaning up the state here means that we put the stable version
			// onto the USB drive, so that future attempts to boot from USB boot from a ChromeOS image.
			//
			// Initially, we will allow the cleanup phase to fail. Consider requiring the cleanup phase to
			// succeed in the future.
			PlanClosing: setAllowFail(auditUSBTeardownPlan(), true),
		},
	}
}

// auditUSBTeardownPlan tears stuff down during audit.
func auditUSBTeardownPlan() *Plan {
	// Copy over the generic close actions.
	actions := crosClosePlan().Actions
	// Download stable image to USB-key, as an action, is primarily
	// intended for the deploy use-case. Add in the deploy actions here
	// so we can reuse it as part of audit USB teardown.
	for k, v := range deployActions() {
		if actions[k] == nil {
			actions[k] = v
		}
	}
	// We need the action `Check if last provision was good`
	for k, v := range crosRepairActions() {
		if actions[k] == nil {
			actions[k] = v
		}
	}

	return &Plan{
		CriticalActions: []string{
			"Download stable image to USB-key",
			"Stop servod",
		},
		Actions: actions,
	}
}
