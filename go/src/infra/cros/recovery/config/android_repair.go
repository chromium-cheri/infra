// Copyright 2022 The ChromiumOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"path/filepath"

	"google.golang.org/protobuf/types/known/durationpb"
)

const (
	adbVendorKey = "/var/lib/android_keys/arc.adb_key"
)

// AndroidRepairConfig provides config for repair android task.
func AndroidRepairConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanAndroid,
			PlanClosing,
		},
		Plans: map[string]*Plan{
			PlanAndroid: setAllowFail(androidRepairPlan(), false),
			PlanClosing: setAllowFail(androidClosePlan(), true),
		}}
}

func androidRepairPlan() *Plan {
	return &Plan{
		AllowFail: false,
		CriticalActions: []string{
			"dut_state_repair_failed",
			"Validate DUT info",
			"Associated host is pingable",
			"Associated host is accessible over SSH",
			"Associated host is labstation",
			"Associated host FS is writeable",
			"Lock associated host",
			"Associated host has vendor key",
			"Associated host has adb",
			"Adb server is running",
			"DUT is accessible over adb",
			"DUT is rooted",
			"Reset DUT",
			"Wait for DUT",
			"dut_state_ready",
		},
		Actions: androidRepairActions(),
	}
}

func androidRepairActions() map[string]*Action {
	return map[string]*Action{
		"dut_state_repair_failed": {
			RunControl: RunControl_RUN_ONCE,
		},
		"Validate DUT info": {
			Docs:     []string{"Check Android DUT info for repair."},
			ExecName: "sample_pass",
			Dependencies: []string{
				"dut_has_name",
				"android_dut_has_board_name",
				"android_dut_has_model_name",
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
			},
		},
		"Associated host is pingable": {
			Docs: []string{
				"This verifier checks whether associated host of the DUT is reachable over ping. ",
				"This should happen as soon as the network driver gets loaded and the network becomes operational.",
			},
			ExecName:    "android_associated_host_ping",
			ExecTimeout: &durationpb.Duration{Seconds: 15},
			Dependencies: []string{
				"android_dut_has_associated_host",
			},
		},
		"Associated host is accessible over SSH": {
			Docs: []string{
				"This verifier checks whether associated host of the DUT is accessible over ssh.",
			},
			ExecName:    "android_associated_host_ssh",
			ExecTimeout: &durationpb.Duration{Seconds: 30},
			Dependencies: []string{
				"android_dut_has_associated_host",
			},
		},
		"Associated host is labstation": {
			Docs: []string{
				"This verifier checks whether associated host of the DUT is a labstation.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
			},
			ExecName: "android_associated_host_is_labstation",
		},
		"Lock associated host": {
			Docs: []string{
				"Creates a file to indicate that the associated host is in use.",
			},
			Conditions: []string{
				"Associated host FS is writeable",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
			},
			ExecName:   "android_associated_host_lock",
			RunControl: RunControl_ALWAYS_RUN,
		},
		"Associated host FS is writeable": {
			Docs: []string{
				"This verifier checks whether associated host FS is writeable.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
			},
			ExecName: "android_associated_host_fs_is_writable",
		},
		"Associated host has vendor key": {
			Docs: []string{
				"This verifier checks whether a valid vendor key is provisioned to associated host of the DUT.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
			},
			ExecName: "android_associated_host_has_vendor_key",
			ExecExtraArgs: []string{
				adbVendorKey,
			},
		},
		"Associated host has adb": {
			Docs: []string{
				"This verifier checks whether associated host of the DUT has adb installed.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
			},
			ExecName: "android_associated_host_has_adb",
		},
		"Adb server is running": {
			Docs: []string{
				"Ensures that Adb server is running on associated host of the DUT.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has vendor key",
				"Associated host has adb",
				"Adb server is stopped",
			},
			ExecName: "android_associated_host_start_adb",
			ExecExtraArgs: []string{
				filepath.Dir(adbVendorKey),
			},
		},
		"Adb server is stopped": {
			Docs: []string{
				"Stops Adb server if it is running on associated host of the DUT.",
			},
			Dependencies: []string{
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has adb",
			},
			ExecName: "android_associated_host_stop_adb",
		},
		"DUT is accessible over adb": {
			Docs: []string{
				"This verifier checks whether the DUT is accessible over adb.",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has vendor key",
				"Associated host has adb",
				"Adb server is running",
			},
			ExecName: "android_dut_is_accessible",
			RecoveryActions: []string{
				"Schedule associated host reboot and fail",
			},
		},
		"Schedule associated host reboot and fail": {
			Docs: []string{
				"Schedules reboot of the DUT associated host and fails repair till the next run.",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				//"android_associated_host_schedule_reboot",
			},
			ExecName:   "sample_fail",
			RunControl: RunControl_ALWAYS_RUN,
		},
		"DUT is rooted": {
			Docs: []string{
				"This verifier checks whether the DUT is rooted.",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has vendor key",
				"Associated host has adb",
				"Adb server is running",
				"DUT is accessible over adb",
			},
			ExecName: "android_dut_is_rooted",
		},
		"Reset DUT": {
			Docs: []string{
				"Resets DUT to factory settings.",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has vendor key",
				"Associated host has adb",
				"Adb server is running",
				"DUT is accessible over adb",
				"DUT is rooted",
			},
			ExecName: "android_dut_reset",
		},
		"Wait for DUT": {
			Docs: []string{
				"Waits for DUT to become available.",
			},
			Dependencies: []string{
				"android_dut_has_serial_number",
				"android_dut_has_associated_host",
				"Associated host is accessible over SSH",
				"Associated host is labstation",
				"Associated host has vendor key",
				"Associated host has adb",
				"Adb server is running",
				"DUT is accessible over adb",
				"DUT is rooted",
				"Reset DUT",
				"android_wait_for_offline_dut",
				"Sleep 60s",
			},
			ExecName:    "android_wait_for_online_dut",
			ExecTimeout: &durationpb.Duration{Seconds: 180},
		},
		"Sleep 60s": {
			ExecName: "sample_sleep",
			ExecExtraArgs: []string{
				"sleep:60",
			},
			RunControl: RunControl_ALWAYS_RUN,
		},
	}
}

// androidClosePlan provides plan to close android repair tasks.
func androidClosePlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Unlock associated host",
		},
		Actions: map[string]*Action{
			"Unlock associated host": {
				Docs: []string{
					"Removes in-use file to release the associated host.",
				},
				Conditions: []string{
					"android_dut_has_serial_number",
					"android_dut_has_associated_host",
					"android_associated_host_ssh",
					"android_associated_host_is_labstation",
					"android_associated_host_fs_is_writable",
				},
				ExecName:   "android_associated_host_unlock",
				RunControl: RunControl_ALWAYS_RUN,
			},
		},
	}
}
