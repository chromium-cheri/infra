// Copyright 2023 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import "google.golang.org/protobuf/types/known/durationpb"

// CrosNoServoRepairConfig provides config for repair tasks for ChromeOS DUTs without servo.
func CrosNoServoRepairConfig() *Configuration {
	return &Configuration{
		PlanNames: []string{
			PlanCrOS,
		},
		Plans: map[string]*Plan{
			PlanCrOS: {
				AllowFail: false,
				CriticalActions: []string{
					"Set state: repair_failed",
					"Device is SSHable",
					"Ensure firmware is in good state",
					"RO Firmware validations without servo",
					"Match provision labels",
					"Set state: ready",
				},
				Actions: map[string]*Action{
					"Set state: repair_failed": {
						Docs: []string{
							"The action set devices with state means that repair tsk did not success to recover the devices.",
						},
						ExecName: "dut_set_state",
						ExecExtraArgs: []string{
							"state:repair_failed",
						},
						RunControl:    RunControl_RUN_ONCE,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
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
					"Check if RO firmware locked": {
						Docs: []string{
							"Check if RO firmware is locked.",
						},
						ExecName: "dut_ro_firmware_locked",
					},
					"Ensure firmware is in good state": {
						Docs: []string{
							"Ensure that firmware is in good state.",
						},
						Conditions: []string{
							"Check if RO firmware locked",
						},
						Dependencies: []string{
							"Internal storage is responsive",
						},
						ExecName: "cros_is_firmware_in_good_state",
						RecoveryActions: []string{
							"Fix FW on the DUT to match stable-version and wait to boot",
						},
					},
					"Internal storage is responsive": {
						Docs: []string{
							"Verify that internal storage is responsive",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_is_file_system_writable",
						ExecExtraArgs: []string{
							"paths:/mnt/stateful_partition,/var/tmp,/mnt/stateful_partition/encrypted",
						},
						RecoveryActions: []string{
							"Quick provision OS",
							"Repair by powerwash",
						},
					},
					"Repair by powerwash": {
						Docs: []string{
							"Install the stable test image designated for the DUT.",
						},
						Dependencies: []string{
							"Write factory-install-reset to file system",
							"Simple reboot",
							"Wait to be SSHable (normal boot)",
							"Quick provision OS",
						},
						ExecName: "sample_pass",
					},
					"Write factory-install-reset to file system": {
						ExecName: "cros_run_shell_command",
						ExecExtraArgs: []string{
							"echo \"fast safe\" > /mnt/stateful_partition/factory_install_reset",
						},
						AllowFailAfterRecovery: true,
					},
					"Simple reboot": {
						Docs: []string{
							"Simple un-blocker reboot.",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_run_command",
						ExecExtraArgs: []string{
							"host:dut",
							"command:reboot",
							"background:true",
						},
						RunControl: RunControl_ALWAYS_RUN,
					},
					"Quick provision OS": {
						Docs: []string{
							"Install stable OS on the device.",
						},
						Dependencies: []string{
							"has_stable_version_cros_image",
							"Device is SSHable",
						},
						ExecName:    "cros_provision",
						ExecTimeout: &durationpb.Duration{Seconds: 3600},
					},
					"Provision OS if needed": {
						Docs: []string{
							"Perform provision OS if device is not running on it.",
						},
						Conditions: []string{
							"has_stable_version_cros_image",
							"cros_not_on_stable_version",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName:    "cros_provision",
						ExecTimeout: &durationpb.Duration{Seconds: 3600},
					},
					"RO Firmware validations without servo": {
						Docs: []string{
							"Check if the version of RO firmware on DUT matches the stable firmware version.",
						},
						Conditions: []string{
							"Check if RO firmware locked",
							"has_stable_version_fw_version",
							"has_stable_version_fw_image",
						},
						ExecName: "cros_is_on_ro_firmware_stable_version",
						RecoveryActions: []string{
							"Fix FW on the DUT to match stable-version and wait to boot",
						},
					},
					"Fix FW on the DUT to match stable-version and wait to boot": {
						Docs: []string{
							"Update firmware from the host and reboot, then wait for host be available for SSH.",
						},
						Dependencies: []string{
							"Fix FW on the DUT to match stable-version",
							"Simple reboot",
							"Wait to be SSHable (normal boot)",
						},
						ExecName: "sample_pass",
					},
					"Fix FW on the DUT to match stable-version": {
						Docs: []string{
							"Download firmware image based on stable_version and install via firmware updater from DUT",
							"Update FW required the DUT to be run on stable-version OS.",
							"The reboot is not triggered as part of the action.",
							"Set timeout to 120 minutes = 10 minutes for download + 100 minutes for find and extract AP/EC images + 10 minutes for run updater.",
						},
						Conditions: []string{
							"has_stable_version_cros_image",
							"has_stable_version_fw_image",
						},
						Dependencies: []string{
							"Provision OS if needed",
							"Disable software-controlled write-protect for 'host'",
							"Disable software-controlled write-protect for 'ec'",
						},
						ExecName:    "cros_update_firmware_from_firmware_image",
						ExecTimeout: &durationpb.Duration{Seconds: 7200},
						ExecExtraArgs: []string{
							"mode:recovery",
							"force:true",
							"update_ec_attempt_count:1",
							"update_ap_attempt_count:1",
							"updater_timeout:600",
							"use_cache_extractor:true",
						},
						// Allowed to fail as part of b/236417969 to check affect of it.
						AllowFailAfterRecovery: true,
					},
					"Disable software-controlled write-protect for 'host'": {
						Docs: []string{
							"Disable write-protect fprom 'host'.",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_disable_fprom_write_protect",
						ExecExtraArgs: []string{
							"fprom:host",
						},
						ExecTimeout:            &durationpb.Duration{Seconds: 300},
						AllowFailAfterRecovery: true,
						RunControl:             RunControl_ALWAYS_RUN,
					},
					"Disable software-controlled write-protect for 'ec'": {
						Docs: []string{
							"Disable write-protect fprom 'ec'.",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_disable_fprom_write_protect",
						ExecExtraArgs: []string{
							"fprom:ec",
						},
						ExecTimeout:            &durationpb.Duration{Seconds: 300},
						AllowFailAfterRecovery: true,
						RunControl:             RunControl_ALWAYS_RUN,
					},
					"Match provision labels": {
						Docs: []string{
							"Verify that provision labels is correct.",
						},
						Dependencies: []string{
							"Match CrOS version with provision label",
							"Match job_repo_url with provision label",
						},
						ExecName: "sample_pass",
					},
					"Match CrOS version with provision label": {
						Docs: []string{
							"Verify that cros-version match version on the host.",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_match_cros_version_to_inventory",
						RecoveryActions: []string{
							"Update provisioned info",
						},
					},
					"Match job_repo_url with provision label": {
						Docs: []string{
							"Verify that job_repo_url matches the version on the host.",
						},
						Dependencies: []string{
							"Device is SSHable",
						},
						ExecName: "cros_match_job_repo_url_version_to_inventory",
						RecoveryActions: []string{
							"Update provisioned info",
						},
					},
					"Update provisioned info": {
						Docs: []string{
							"Read and update cros-provision labels.",
						},
						Dependencies: []string{
							"cros_update_provision_os_version",
							"cros_update_job_repo_url",
						},
						ExecName:   "sample_pass",
						RunControl: RunControl_ALWAYS_RUN,
					},
					"Set state: ready": {
						Docs: []string{
							"The action set devices with state ready for the testing.",
						},
						ExecName: "dut_set_state",
						ExecExtraArgs: []string{
							"state:ready",
						},
						RunControl:    RunControl_RUN_ONCE,
						MetricsConfig: &MetricsConfig{UploadPolicy: MetricsConfig_SKIP_ALL},
					},
					"Wait to be SSHable (normal boot)": {
						// No recovery actions as that is help action.
						Docs: []string{
							"Try to wait device to be sshable after the device being rebooted.",
							"Waiting time 150 seconds.",
						},
						ExecName:    "cros_ssh",
						ExecTimeout: &durationpb.Duration{Seconds: 150},
						RunControl:  RunControl_ALWAYS_RUN,
					},
				},
			},
		},
	}
}
