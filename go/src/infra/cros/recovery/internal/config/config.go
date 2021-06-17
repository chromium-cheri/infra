// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and read configs.
package config

import (
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/plan"
)

// TODO(otabek@): Implement logic to load config from file.
// TODO(otabek@): Implement default plans.
// TODO(otabek@): Implement verification of actions loop.

// LoadPlans loads plans from the config.
func LoadPlans(planNames []string) (map[string]*plan.Plan, error) {
	pm := make(map[string]*plan.Plan)
	for _, name := range planNames {
		p, err := createPlan(name)
		if err != nil {
			return nil, errors.Annotate(err, "load plans").Err()
		}
		pm[p.Name] = p
	}
	return pm, nil
}

func createPlan(name string) (*plan.Plan, error) {
	// TODO(otabek@): Extract struct as proto based on design and load them like from file.
	actions := []struct {
		Name         string
		ExecName     string
		Dependencies []string
		Recoveries   []string
		AllowFail    bool
	}{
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
			Name:     "always_pass",
			ExecName: "sample_pass",
		},
		{
			Name:      "always_fail",
			ExecName:  "sample_fail",
			AllowFail: true,
			Recoveries: []string{
				"always_pass",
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
	am := make(map[string]*plan.Action)
	for _, as := range actions {
		if _, ok := am[as.Name]; ok {
			return nil, errors.Reason("create plan %q: duplicate action %q", name, as.Name).Err()
		}
		a := &plan.Action{
			Name:      as.Name,
			ExecName:  as.Name,
			AllowFail: false,
		}
		if as.ExecName != "" {
			a.ExecName = as.ExecName
		}
		if as.AllowFail {
			a.AllowFail = true
		}
		for _, d := range as.Dependencies {
			da, ok := am[d]
			if !ok {
				return nil, errors.Reason("create plan %q: dependency %q need to be described in actions before usage", name, d).Err()
			}
			a.Dependencies = append(a.Dependencies, da)
		}
		am[a.Name] = a
	}
	p := &plan.Plan{
		Name:      name,
		AllowFail: false,
	}
	planVerifiers := []string{
		"always_fail",
		"dut_ping",
		"dut_ssh",
	}
	for _, v := range planVerifiers {
		a, ok := am[v]
		if !ok {
			return nil, errors.Reason("create plan %q: verifier %q is not described in actions", name, v).Err()
		}
		p.Verifiers = append(p.Verifiers, a)
	}
	return p, nil
}
