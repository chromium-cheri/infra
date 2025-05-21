// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"google.golang.org/protobuf/types/known/durationpb"
)

// pasitRepairPlan includes actions to repair PASIT testbeds.
func pasitRepairPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Container is running",
			"Reset switches",
			"Audit switches",
		},
		Actions: map[string]*Action{
			"Container is running": {
				Docs: []string{
					"Verifies that the container's address is in the context scope.",
				},
				ExecName: "ctr_passport_address_in_scope",
				RecoveryActions: []string{
					"Connect to existing container",
					"Start container",
				},
			},
			"Connect to existing container": {
				ExecName: "pasit_connect_to_existing_container",
				Docs: []string{
					"Connects to an existing container and opens a client to it.",
				},
				ExecTimeout: &durationpb.Duration{Seconds: 120},
			},
			"Start container": {
				ExecName: "ctr_passport_start",
				Docs: []string{
					"Starts a PassPort container and opens a client to it.",
				},
				Conditions: []string{
					"Run only on Satlab",
					"CrosToolRunner is up",
				},
				ExecTimeout: &durationpb.Duration{Seconds: 120},
			},
			"Reset switches": {
				ExecName: "ctr_passport_reset_switches",
				Docs: []string{
					"Resets all switches connected to the host.",
				},
				Dependencies: []string{
					"Container is running",
				},
				ExecTimeout: &durationpb.Duration{Seconds: 120},
			},
			"Audit switches": {
				ExecName: "pasit_audit_switches",
				Docs: []string{
					"Verifies that the switches reported by passport match those reported by PassPort.",
				},
				Dependencies: []string{
					"Container is running",
				},
				ExecTimeout: &durationpb.Duration{Seconds: 120},
			},
			"CrosToolRunner is up": {
				Docs: []string{
					"Verify that cros-tool-runner service is up and running, ",
					"the tool expected to start as part of system preparation.",
				},
				ExecName: "ctr_is_up",
			},
			"Run only on Satlab": {
				Docs: []string{
					"Verify that DUT name is belong Satlab.",
				},
				ExecName: "dut_regex_name_match",
				ExecExtraArgs: []string{
					"regex:^satlab",
				},
			},
		},
	}
}
