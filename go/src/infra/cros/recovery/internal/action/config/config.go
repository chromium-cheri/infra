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

// Plan holds plan info
type Plan struct {
	// Unique name.
	// Strategy has predefined list of plans used by default.
	// Example: plan_servo, plan_cros_dut, plan_cros_dut_with_servo
	Name string
	// List of minimal verification to count the setup passed
	Verifiers []string
	// Settings for actions to allow change dependencies and list of repair actions.
	// This option will not be available in the early versions.
	Actions []*Action
}

// Action finds action from the plan by name.
func (p *Plan) Action(actionName string) (*Action, error) {
	if p == nil {
		return nil, errors.Reason("Plan is not provided").Err()
	}
	for _, action := range p.Actions {
		if action.Name == actionName {
			return action, nil
		}
	}
	return nil, errors.Reason("Action with name: %s is not found", actionName).Err()
}

// Config hold config info for plans which can be executed.
type Config struct {
	// Special plan per platform to run.
	plans []*Plan
}

// Plan finds plan from config by name.
func (c *Config) Plan(planName string) (*Plan, error) {
	if c == nil {
		return nil, errors.Reason("Config is not provided").Err()
	}
	for _, plan := range c.plans {
		if plan.Name == planName {
			return plan, nil
		}
	}
	return nil, errors.Reason("Plan with provided name: %s not found", planName).Err()
}
