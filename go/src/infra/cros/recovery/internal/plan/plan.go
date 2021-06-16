// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package plan provides struts and functionality to use plans and actions.
package plan

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/plan/execs"
)

// Plan describes a recovery plan, including the verification actions used to determine success and any actions needed for repair.
type Plan struct {
	// Unique name.
	// Can be used only predefined names of plans.
	// Example: PlanVerifyDUT, PlanVerifyDUTWithServo
	Name string
	// List of minimal verification to count the setup passed
	Verifiers []string
	// Settings for actions to allow change dependencies and list of repair actions.
	// This option will not be available in the early versions.
	Actions map[string]*Action
	// If set true then the plan is allowed to fail without affecting the final result.
	AllowFail bool
}

// FindAction finds action from the plan by name.
func (p *Plan) FindAction(name string) (*Action, error) {
	if action, ok := p.Actions[name]; ok {
		return action, nil
	}
	return nil, errors.Reason("find action %q: unknown action", name).Err()
}

// Run executes the plan.
func (p *Plan) Run(ctx context.Context, args *execs.RunArgs) error {
	return run(ctx, p, args)
}
