// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package recovery

import (
	"io"
	"strings"
)

// Default cobfiguration with all planes supported by engine.
// WHen you change or add new plan please be suer that is working
// and predictable.
// TODO(otabek@): Add plan for labstation.
// TODO(vkjoshi@): Add plans for Servo and DUT.
const defaultConfig = `
{
	"plans":{
		"labstation_repair":{
			"critical_actions": [
				"dut_state_repair_failed",
				"has_dut_name",
				"cros_ssh",
				"cros_os_version_match",
				"booted_from_right_kernel",
				"reboot_by_request",
				"cros_provision_read_os_version",
				"cros_provision_update_job_repo_url",
				"dut_state_ready"
			],
			"actions": {
				"cros_os_version_match":{
					"conditions": [
						"has_stable_version_cros_image"
					]
				},
				"cros_stop_powerd":{
					"allow_fail_after_recovery": true
				},
				"cros_clear_tpm_owner_request":{
					"docs":[
						"In some cases, the update flow puts the TPM into a state such that it fails verification.",
						"We don't know why. However, this call papers over the problem by clearing the TPM during the reboot.",
						"We ignore failures from 'crossystem'.",
						"Although failure here is unexpected, and could signal a bug, the point of the exercise is to paper over problems."
					],
					"allow_fail_after_recovery": true
				},
				"reboot":{
					"docs":[
						"Before reboot we need stop powerd service as we assume we have issue with boting By trigger power if labstation will not boot by normal mode."
					],
					"exec_name": "cros_reboot",
					"exec_timeout": {
						"seconds": 120
					},
					"dependencies":[
						"cros_stop_powerd",
						"labstation_remove_reboot_request"
					],
					"allow_fail_after_recovery": true
				},
				"booted_from_right_kernel":{
					"docs":[
						"Verified if kernel has update and waiting for update.",
						"Kernel can wait for reboot as provisioning is not doing reboot by default for labstations."
					],
					"exec_name": "cros_has_kernel_update",
					"conditions": [
						"labstation_hasnt_no_reboot_request",
						"cros_has_no_running_provision",
						"labstation_no_servo_in_use"
					],
					"recovery_actions":[
						"cros_clear_tpm_owner_request",
						"reboot"
					]
				},
				"reboot_by_request":{
					"docs":[
						"Some DUTs can request reboot labsattion is they has issue with servo-nic or other issues with servo-host."
					],
					"exec_name": "labstation_has_reboot_request",
					"conditions": [
						"labstation_hasnt_no_reboot_request",
						"cros_has_no_running_provision",
						"labstation_no_servo_in_use",
						"labstation_is_up_6_hours"
					],
					"recovery_actions":[
						"reboot"
					]
				},
				"cros_ssh":{
					"recovery_actions":[
						"rpm_power_cycle"
					]
				},
				"rpm_power_cycle":{
					"run_control": 1
				}
			}
		},
		"servo_repair":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {},
			"allow_fail": true
		},
		"chameleon_repair":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {},
			"allow_fail": true
		},
		"bluetooth_peer_repair":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {},
			"allow_fail": true
		},
		"cros_repair":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {}
		},
		"labstation_deploy":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {}
		},
		"cros_deploy":{
			"critical_actions": [
				"sample_pass"
			],
			"actions": {}
		}
	}
}
 `

// DefaultConfig provides default config for recovery engine.
func DefaultConfig() io.Reader {
	return strings.NewReader(defaultConfig)
}
