package config

import (
	"go.chromium.org/luci/common/errors"
)

type Action struct {
	// Unique name of action.
	Name string
	// Code of the execution block. The code of action will be used if not provided.
	ExecName string
	// List of action codes which have to pass to start execution of this action.
	Dependencies []string
	// Actions which will be executed if the check faction returns fail status.
	NextActions []string
}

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

func (p *Plan) Action(actionName string) (*Action, error) {
	if p == nil {
		return nil, errors.Reason("Plan is not provided").Err()
	}
	for _, action := range p.Actions {
		if action.Name == actionName {
			return action, nil
		}
	}
	return nil, errors.Reason("Action with name: %s is not present", actionName).Err()
}

// Config hold config info for plans which can be executed.
type Config struct {
	// Special plan per platform to run.
	plans []*Plan
}

func (c *Config) Plan(planName string) (*Plan, error) {
	if c == nil {
		return nil, errors.Reason("Config is not provided").Err()
	}
	for _, plan := range c.plans {
		if plan.Name != planName {
			continue
		}
		err := plan.verify()
		return plan, err
	}
	return nil, errors.Reason("Plan with provided name: %s not found", planName).Err()
}

func (p *Plan) verify() error {
	// TODO (otabek@): add verification logic
	// 1) Verify cycle dependencies
	return nil
}
