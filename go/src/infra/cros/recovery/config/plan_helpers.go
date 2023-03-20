// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"fmt"

	"go.chromium.org/luci/common/errors"
)

// Remove removes supported types of entries from a configuration.
func (c *Configuration) Remove(typ string) error {
	if err := ValidateRemove(typ); err != nil {
		return err
	}
	if c == nil {
		return nil
	}
	var errs []error
	for _, c := range c.Plans {
		err := c.Remove(typ)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.MultiError(errs).AsError()
}

// Remove removes supported types of entries from a plan.
func (p *Plan) Remove(typ string) error {
	if err := ValidateRemove(typ); err != nil {
		return err
	}
	if p == nil {
		return nil
	}
	var errs []error
	for _, a := range p.Actions {
		err := a.Remove(typ)
		if err != nil {
			errs = append(errs, err)
		}
	}
	return errors.MultiError(errs).AsError()
}

// Remove removes supported types of entries from an action.
func (a *Action) Remove(typ string) error {
	if err := ValidateRemove(typ); err != nil {
		return err
	}
	if a == nil {
		return nil
	}
	switch typ {
	case "recovery":
		a.RecoveryActions = nil
		return nil
	}
	panic(fmt.Sprintf("internal error in .../recovery/config/plan_helpers.go: type %q fell through", typ))
}

// ValidateRemove checks whether the given type is an entity that can be removed.
//
// Removable entities are:
//   - "recovery"
func ValidateRemove(typ string) error {
	switch typ {
	case "recovery":
		return nil
	}
	return errors.Reason("invalid type for removal %q", typ).Err()
}
