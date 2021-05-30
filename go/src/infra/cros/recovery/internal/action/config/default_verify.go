// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and read actions configs.
package config

// DefaultConfig provides deafult config.
func DefaultConfig() *Config {
	return &Config{
		plans: []*Plan{
			planCrosDutWithServo(),
		},
	}
}

func planCrosDutWithServo() *Plan {
	actions := []*Action{
		{
			Name: "servo_host_ping",
			Dependencies: []string{
				"servo_host_info",
			},
		},
		{
			Name: "servo_host_ssh",
			Dependencies: []string{
				"servo_host_ping",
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
		Name: "verify_dut_with_servo",
		Verifiers: []string{
			"servo_host_ssh",
			"dut_ping",
			"dut_ssh",
		},
		Actions: actions,
	}
}
