// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

// CrosAuditUSBConfig audits the USB storage for a servo associated with a ChromeOS DUT.
func CrosAuditUSBConfig() *Configuration {
	// The crosPlan for a USB audit checks to make sure that the device is SSHable, then
	// it sets the USB direction, SSH's into a DUT, and initiates a check.
	crosPlan := &Plan{
		CriticalActions: []string{
			// We defensively set the state to needs repair before every task so that we force
			// a repair once the audit task is complete.
			"Set state: needs_repair",
			// Check that we can SSH to the DUT in question.
			"Device is SSHable",
			// Attempt to audit the USB from the DUT side.
			"audit_usb_from_dut_side",
		},
		Actions:   crosRepairActions(),
		AllowFail: false,
	}

	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanCrOS:    crosPlan,
			PlanClosing: setAllowFail(crosClosePlan(), true),
		},
	}
}
