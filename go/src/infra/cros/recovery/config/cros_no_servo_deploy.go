// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import "google.golang.org/protobuf/types/known/durationpb"

// CrosNoServoDeployConfig provides config for deploy tasks for ChromeOS DUTs without servo.
func CrosNoServoDeployConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{PlanCrOS},
		Plans: map[string]*Plan{
			PlanCrOS: {
				AllowFail: false,
				CriticalActions: []string{
					"Set state: needs_deploy",
					// "check_host_info",
					// "Check stable versions exist",
					// "Device is pingable before deploy",
					// "Device is SSHable",
					// "install_stable_os",
					// "Update provisioned info",
					// "Update inventory info",
					// "validate_rpm",
					// "dut_state_ready",
				},
				Actions: map[string]*Action{
					"Set state: needs_deploy": {
						Docs: []string{
							"The action set devices with request to be redeployed.",
						},
						ExecName: "dut_set_state",
						ExecExtraArgs: []string{
							"state:needs_deploy",
						},
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"check_host_info": {
						Docs: []string{
							"Check basic info for deployment.",
						},
						ExecName: "sample_pass",
						Dependencies: []string{
							"dut_has_name",
							"dut_has_board_name",
							"dut_has_model_name",
						},
					},
					"Check stable versions exist": {
						Docs: []string{
							"Check the DUT has model specific cros, firmware and faft stable_version configured.",
						},
						Dependencies: []string{
							"has_stable_version_cros_image",
							"has_stable_version_fw_version",
						},
						ExecName: "sample_pass",
					},
					"Device is pingable before deploy": {
						Docs: []string{
							"Verify that device is present in setup.",
							"All devices is pingable by default even they have prod images on them.",
							"If device is not pingable then device is off on not connected",
						},
						ExecName:    "cros_ping",
						ExecTimeout: &durationpb.Duration{Seconds: 15},
						RecoveryActions: []string{
							"Power cycle DUT by RPM and wait",
						},
					},
					"Device is SSHable": {
						Docs: []string{
							"Verify that device is reachable by SSH.",
							"Limited to 15 seconds.",
						},
						ExecName:    "cros_ssh",
						ExecTimeout: &durationpb.Duration{Seconds: 15},
						RecoveryActions: []string{
							"Power cycle DUT by RPM and wait",
						},
						RunControl: RunControl_ALWAYS_RUN,
						MetricsConfig: &MetricsConfig{
							UploadPolicy: MetricsConfig_DEFAULT_UPLOAD_POLICY,
						},
					},
					"install_stable_os": {
						Docs: []string{
							"Install stable OS on the device.",
							"Labstation will be rebooted to make it ready for use.",
						},
						ExecName: "cros_provision",
						Conditions: []string{
							"has_stable_version_cros_image",
							"cros_not_on_stable_version",
						},
						ExecTimeout: &durationpb.Duration{
							Seconds: 3600,
						},
					},
					"Update provisioned info": {
						Docs: []string{
							"Read and update cros-provision label.",
						},
						ExecName: "cros_update_provision_os_version",
					},
					"Update inventory info": {
						Docs: []string{
							"Updating device info in inventory.",
						},
						ExecName: "sample_pass",
						Dependencies: []string{
							"cros_ssh",
							"cros_update_hwid_to_inventory",
							"cros_update_serial_number_inventory",
						},
					},
					"validate_rpm": {
						Docs: []string{
							"Validate and update rpm_state.",
							"The execs is not ready yet.",
						},
						ExecName: "rpm_audit_without_battery",
						ExecTimeout: &durationpb.Duration{
							Seconds: 600,
						},
						Conditions: []string{
							"has_rpm_info",
						},
					},
					"Power cycle DUT by RPM and wait": {
						Docs: []string{
							"Perform RPM cycle and wait to device to boot back.",
						},
						Conditions: []string{
							"has_rpm_info",
						},
						Dependencies: []string{
							"rpm_power_cycle",
							"Wait to be pingable (normal boot)",
						},
						ExecName:   "sample_pass",
						RunControl: RunControl_ALWAYS_RUN,
					},
					"Wait to be pingable (normal boot)": {
						// No recovery actions as that is help action.
						Docs: []string{
							"Wait DUT to be pingable after some action on it.",
							"Waiting time 150 seconds.",
						},
						ExecName:    "cros_ping",
						ExecTimeout: &durationpb.Duration{Seconds: 150},
						RunControl:  RunControl_ALWAYS_RUN,
					},
				},
			},
		},
	}
}
