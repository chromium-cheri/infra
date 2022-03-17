// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
)

// PoserStateValue specifies value to set for power_state.
type PoserStateValue string

const (
	powerStateControl = "power_state"
	// Power on the device.
	PowerStateValueON PoserStateValue = "on"
	// Power off the device.
	PowerStateValueOFF PoserStateValue = "off"
	// Cold reset the device.
	PowerStateValueReset PoserStateValue = "reset"
	// Request boot device in recovery mode.
	PowerStateValueRecoveryMode PoserStateValue = "rec"
)

// SetPowerState change the state of power_state control on servod.
//
// Control implemented as call of the function by this reason it does not have getter.
func SetPowerState(ctx context.Context, servod components.Servod, val PoserStateValue) error {
	if err := servod.Set(ctx, powerStateControl, string(val)); err != nil {
		return errors.Annotate(err, "power state %q", val).Err()
	}
	return nil
}
