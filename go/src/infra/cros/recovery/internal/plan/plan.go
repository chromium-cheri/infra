// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package config provides struts to holds and execution plans.
package plan

import (
	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/action"
)

// List of plans predefined by system.
const (
	PlanVerifyDUT          = "plan_verify_dut"
	PlanVerifyServo        = "plan_verify_servo"
	PlanVerifyDUTWithServo = "plan_verify_dut_with_servo"
)

// Plan holds plan info with list of verifiers which has to pass to count plan successful executed.
type Plan struct {
	// Unique name.
	// Can be used only predefined names of plans.
	// Example: PlanVerifyDUT, PlanVerifyDUTWithServo
	Name string
	// List of minimal verification to count the setup passed
	Verifiers []string
	// Settings for actions to allow change dependencies and list of repair actions.
	// This option will not be available in the early versions.
	Actions map[string]*action.Action
}

// Verify verifies internal data.
func (p *Plan) Verify() error {
	if p.Name == "" {
		return errors.Reason("verify plan: name is not provided").Err()
	}
	if len(p.Verifiers) == 0 {
		return errors.Reason("verify plan %q: plan has to have at least one verifier", p.Name).Err()
	}
	if len(p.Actions) == 0 {
		return errors.Reason("verify plan %q: plan has to have at least one action", p.Name).Err()
	}
	for _, v := range p.Verifiers {
		if _, ok := p.Actions[v]; !ok {
			return errors.Reason("verify plan %q: action %q used as verifier and not provided as action", p.Name, v).Err()
		}
	}
	// TODO (otabek): Add logic to verify all cases.
	return nil
}

// FindAction finds action from the plan by name.
func (p *Plan) FindAction(name string) (*action.Action, error) {
	if p == nil {
		return nil, errors.Reason("find action %q: plan is not provided", name).Err()
	}
	if action, ok := p.Actions[name]; ok {
		return action, nil
	}
	return nil, errors.Reason("find action %q: unknown action", name).Err()
}
