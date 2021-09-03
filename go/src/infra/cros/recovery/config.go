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
				"is_enrollment_in_clean_state"
			],
			"actions": {}
		},
		"servo_repair":{
			"critical_actions": [
				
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
				"cros_ssh",
				"cros_reboot", 
				"cros_match_stable_os_version_to_device", 
				"cros_is_default_boot_from_disk", 
				"cros_is_not_in_dev_mode", 
				"cros_match_hwid_to_inventory", 
				"cros_match_serial_number_inventory", 
				"cros_is_file_system_writable", 
				"cros_is_python_working", 
				"cros_has_EXT4fs_not_occurred", 
				"is_enrollment_in_clean_state", 
				"is_power_battery_plugged", 
				"is_power_ac_plugged", 
				"is_file__provision_fail_not_present"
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
