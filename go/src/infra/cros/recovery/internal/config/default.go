// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"infra/cros/recovery/internal/plan"
)

// NOTE: That is just fake plan for local testing during developing local TLW with actions lib. The correct/final plans will be introduced later.
// TODO(otabek@): Replace with real plans configuration

// Default creates default config.
func Default() *Config {
	c := &Config{plans: make(map[string]*plan.Plan)}
	plans := []*plan.Plan{
		createPlan(PlanRepairDUT, false, []string{
			"dut_rpm_info",
			"dut_ping",
			"dut_ssh",
			"servo_host_servod_stop",
		}),
		createPlan(PlanRepairServo, true, []string{
			"servo_host_ping",
			"servo_host_ssh",
			"servod_lidopen",
		}),
		createPlan(PlanRepairLabstation, false, []string{
			"dut_rpm_info",
			"dut_ping",
			"dut_ssh",
		}),
	}
	for _, p := range plans {
		c.plans[p.Name] = p
	}
	return c
}

func createPlan(name string, canFail bool, verifiers []string) *plan.Plan {
	// TODO(otabek@): Create separate actions collectionper plan.
	actions := []*plan.Action{
		{
			Name:    "dut_rpm_info",
			CanFail: true,
		}, {
			Name: "servo_host_info",
		}, {
			Name: "servo_host_ping",
		}, {
			Name: "servo_host_ssh",
			Dependencies: []string{
				"servo_host_ping",
			},
		}, {
			Name: "servo_host_servod_init",
			Dependencies: []string{
				"servo_host_ssh",
			},
		}, {
			Name: "servod_echo",
			Dependencies: []string{
				"servo_host_servod_init",
				"servo_host_ssh",
			},
		}, {
			Name: "servod_lidopen",
			Dependencies: []string{
				"servo_host_ssh",
				"servod_echo",
			},
		}, {
			Name:     "fake_recovery_fail",
			ExecName: "sample_fail",
			Dependencies: []string{
				"fake_dependency_pass",
			},
		}, {
			Name:     "fake_recovery_pass",
			ExecName: "sample_pass",
			Dependencies: []string{
				"fake_dependency_pass",
			},
		}, {
			Name:     "fake_dependency_pass",
			ExecName: "sample_pass",
		}, {
			Name: "servod_ec_reset",
			Dependencies: []string{
				"fake_dependency_pass",
			},
		}, {
			Name:    "servo_host_servod_stop",
			CanFail: true,
		}, {
			Name: "dut_ping",
			Recoveries: []string{
				"fake_recovery_pass",
				"fake_recovery_fail",
				"servod_ec_reset",
			},
		}, {
			Name: "dut_ssh",
			Dependencies: []string{
				"dut_ping",
			},
			Recoveries: []string{
				"servod_ec_reset",
			},
		},
	}
	p := &plan.Plan{
		Name:      name,
		Verifiers: verifiers,
		Actions:   make(map[string]*plan.Action),
		CanFail:   canFail,
	}
	for _, a := range actions {
		p.Actions[a.Name] = a
	}
	return p
}
