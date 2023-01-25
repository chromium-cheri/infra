// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"google.golang.org/protobuf/types/known/durationpb"
)

// go run ../../cmd/mallet/main.go config > /tr/plan &&  go run ../../cmd/mallet/main.go recovery -config /tr/plan -latest satlab-0wgtfqin2033836b-treeya-v41

func servoRecoveryBootPlan() *Plan {
	return &Plan{
		CriticalActions: []string{
			"Verify servod is responsive",
			"dut-control image_usbkey_direction:dut_sees_usbkey",
			// "test recovery by dut-control",
			"test recovery by servod",
			"servo power_state:off",
			"servo image_usbkey_pwr:off",
			"servo servo_pd_role:src",
			"Verify servod is responsive",
			"sleep:60",
			"Verify servod is responsive",
			"test recovery by servod",
			"servo power_state:off",
			"servo image_usbkey_pwr:off",
			"servo servo_pd_role:src",
			"Verify servod is responsive",
		},
		Actions: map[string]*Action{
			"test recovery by servod": {
				Dependencies: []string{
					"Cold reset by servo and wait for SSH",
					"Device NOT booted from USB-drive",
					"servo servo_pd_role:src",
					// "servo image_usbkey_direction:servo_sees_usbkey",
					"sleep:10",
					"servo power_state:off",
					"servo image_usbkey_direction:dut_sees_usbkey",
					"servo servo_pd_role:snk",
					"servo power_state:rec",
					"Wait to be SSHable (normal boot)",
					"dut list visible devices",
					"Device booted from USB-drive",
				},
				ExecName:               "sample_pass",
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"test recovery by dut-control": {
				Dependencies: []string{
					"Cold reset by servo and wait for SSH",
					"Device NOT booted from USB-drive",
					"dut-control servo_pd_role:src",
					// "dut-control image_usbkey_direction:servo_sees_usbkey",
					"sleep:10",
					"dut-control power_state:off",
					"dut-control image_usbkey_direction:dut_sees_usbkey",
					"dut-control servo_pd_role:snk",
					"dut-control power_state:rec",
					"Wait to be SSHable (normal boot)",
					"dut list visible devices",
					"Device booted from USB-drive",
				},
				ExecName:               "sample_pass",
				RunControl:             RunControl_RUN_ONCE,
				AllowFailAfterRecovery: true,
			},
			"servo power_state:off": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:power_state",
					"string_value:off",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo power_state:rec": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:power_state",
					"string_value:rec",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo servo_pd_role:snk": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:servo_pd_role",
					"string_value:snk",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo servo_pd_role:src": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:servo_pd_role",
					"string_value:src",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo image_usbkey_direction:servo_sees_usbkey": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:image_usbkey_direction",
					"string_value:servo_sees_usbkey",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo image_usbkey_direction:dut_sees_usbkey": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:image_usbkey_direction",
					"string_value:dut_sees_usbkey",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"servo image_usbkey_pwr:off": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:image_usbkey_pwr",
					"string_value:off",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"sleep:10": {
				ExecName: "sample_sleep",
				ExecExtraArgs: []string{
					"sleep:10",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"sleep:60": {
				ExecName: "sample_sleep",
				ExecExtraArgs: []string{
					"sleep:60",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control power_state:off": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control power_state:off",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control power_state:rec": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control power_state:rec",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control servo_pd_role:snk": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control servo_pd_role:snk",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control servo_pd_role:src": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control servo_pd_role:src",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control image_usbkey_direction:servo_sees_usbkey": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control image_usbkey_direction:servo_sees_usbkey",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut-control image_usbkey_direction:dut_sees_usbkey": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:servo",
					"command:dut-control image_usbkey_direction:dut_sees_usbkey",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"dut list visible devices": {
				ExecName: "cros_run_command",
				ExecExtraArgs: []string{
					"host:dut",
					"command:lsblk",
				},
				RunControl:             RunControl_ALWAYS_RUN,
				AllowFailAfterRecovery: true,
			},
			"Cold reset by servo and wait for SSH": {
				Docs: []string{
					"This repair action will use servod command to reset power_state on the DUT.",
					"TODO: (blocked by: b/221083688) Collect logs from a successfully repaired DUT.",
				},
				Dependencies: []string{
					"Verify servod is responsive",
					"Cold reset DUT by servo",
					"Wait to be SSHable (normal boot)",
				},
				ExecName:   "sample_pass",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Wait to be SSHable (normal boot)": {
				ExecName:    "cros_ssh_dut",
				ExecTimeout: &durationpb.Duration{Seconds: 150},
				RunControl:  RunControl_ALWAYS_RUN,
			},
			"Verify servod is responsive": {
				ExecName: "servod_can_read_all",
				ExecExtraArgs: []string{
					"commands:serialname,ec_board,ec_system_powerstate",
					// "any_one:true",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Cold reset DUT by servo": {
				ExecName: "servo_set",
				ExecExtraArgs: []string{
					"command:power_state",
					"string_value:reset",
				},
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Device NOT booted from USB-drive": {
				Docs: []string{
					"Verify that device was not booted from USB-drive.",
				},
				Conditions: []string{
					"Device booted from USB-drive",
				},
				ExecName:   "sample_fail",
				RunControl: RunControl_ALWAYS_RUN,
			},
			"Device booted from USB-drive": {
				Docs: []string{
					"Verify that device was booted from USB-drive.",
				},
				ExecName:   "cros_booted_from_external_storage",
				RunControl: RunControl_ALWAYS_RUN,
			},
		},
	}
}
