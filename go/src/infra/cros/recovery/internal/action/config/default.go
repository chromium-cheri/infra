// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and read actions configs.
package config

// List of plans predefined by system.
const (
	PlanVerifyDUT          = "plan_verify_dut"
	PlanVerifyServo        = "plan_verify_servo"
	PlanVerifyDUTWithServo = "plan_verify_dut_with_servo"
)

// Default creates default config.
func Default() *Config {
	return &Config{
		plans: []*Plan{
			planVerifyDutWithServo(),
		},
	}
}

func planVerifyDutWithServo() *Plan {
	actions := []*Action{
		{
			Name: "servo_host_ping",
		},
		{
			Name: "servo_host_ssh",
			Dependencies: []string{
				"servo_host_ping",
			},
		},
		{
			Name: "servod_echo",
			Dependencies: []string{
				"servo_host_ssh",
			},
		},
		{
			Name: "dut_ping",
		},
		{
			Name: "dut_ssh",
			Dependencies: []string{
				"dut_ping",
			},
		},
	}
	return &Plan{
		Name: PlanVerifyDUTWithServo,
		Verifiers: []string{
			"servo_host_ssh",
			"servod_echo",
			"dut_ping",
			"dut_ssh",
		},
		Actions: actions,
	}
}
