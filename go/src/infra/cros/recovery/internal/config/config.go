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

// List of predefined plans.
const (
	PlanRepairDUT        = "repair_dut"
	PlanRepairServo      = "repair_servo"
	PlanRepairLabstation = "repair_labstation"
)

// Config holds information of settings for the process and details how to perform plans and actions.
type Config struct {
	// Plans providing per configuration.
	plans map[string]*plan.Plan
}

// Plan finds plan from config by name.
func (c *Config) FindPlan(name string) (*plan.Plan, error) {
	if p, ok := c.plans[name]; ok {
		return p, nil
	}
	return nil, errors.Reason("find plan %q: unknown plan", name).Err()
}
