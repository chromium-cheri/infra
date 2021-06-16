// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and read configs.
package config

import (
	"infra/cros/recovery/internal/plan"
)

// TODO(otabek@): Implement logic to load config from file.
// TODO(otabek@): Implement default plans.

// LoadPlans loads plans from the config.
func LoadPlans(planNames []string) map[string]*plan.Plan {
	pm := make(map[string]*plan.Plan)
	for _, name := range planNames {
		p := createPlan(name)
		pm[p.Name] = p
	}
	return pm
}

func createPlan(name string) *plan.Plan {
	actions := []*plan.Action{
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
			Name: "dut_ping",
		},
		{
			Name: "dut_ssh",
			Dependencies: []string{
				"dut_ping",
			},
		},
	}
	p := &plan.Plan{
		Name: name,
		Verifiers: []string{
			"dut_ping",
			"dut_ssh",
		},
		Actions:   make(map[string]*plan.Action),
		AllowFail: false,
	}
	for _, a := range actions {
		p.Actions[a.Name] = a
	}
	return p
}
