// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and read actions configs.
package config

import (
	"go.chromium.org/luci/common/errors"
)

// Action holds action info.
type Action struct {
	// Unique human readable short name of the action.
	// Please use names in lowercase and only alphanumeric symbols with underscore.
	// Example: dut_ping, dut_ssh, rpm_cycle, servod_echo.
	Name string
	// Code of the execution block. The name of action will be used if not provided.
	ExecName string
	// List of action names which have to pass to start execution of this action.
	Dependencies []string
}

// Plan holds plan info.
type Plan struct {
	// Unique name.
	// Can provide only predefined list of plans.
	// Example: plan_servo, plan_cros_dut, plan_cros_dut_with_servo
	Name string
	// List of minimal verification to count the setup passed
	Verifiers []string
	// Settings for actions to allow change dependencies and list of repair actions.
	// This option will not be available in the early versions.
	Actions []*Action
}

// Action finds action from the plan by name.
func (p *Plan) Action(name string) (*Action, error) {
	if p == nil {
		return nil, errors.Reason("Find action %q: plan is not provided", name).Err()
	}
	for _, action := range p.Actions {
		if action.Name == name {
			return action, nil
		}
	}
	return nil, errors.Reason("Find action %q: unknown action", name).Err()
}

// Config holds information of settings for the process and details how to perform plans and actions.
type Config struct {
	// Plans providing per configuration.
	plans []*Plan
}

// Plan finds plan from config by name.
func (c *Config) Plan(name string) (*Plan, error) {
	if c == nil {
		return nil, errors.Reason("Find plan %q: config is not provided", name).Err()
	}
	for _, plan := range c.plans {
		if plan.Name == name {
			return plan, nil
		}
	}
	return nil, errors.Reason("Find plan %q: unknown plan", name).Err()
}
