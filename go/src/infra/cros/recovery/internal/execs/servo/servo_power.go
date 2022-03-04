// Copyright 2022 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/log"
)

type PDRole struct {
	role string
}

var (
	PD_ON  = PDRole{servodPdRoleValueSrc}
	PD_OFF = PDRole{servodPdRoleValueSnk}
)

// SetPDRole sets the power-delivery role for servo to the passed
// role-value if the power-delivery control is supported by servod.
func SetPDRole(ctx context.Context, servod components.Servod, role PDRole, pd_required bool) error {
	if err := servod.Has(ctx, servodPdRoleCmd); err != nil {
		msg := fmt.Sprintf("control %q is not supported, cannot set target role %q", servodPdRoleCmd, role)
		log.Info(ctx, "Set PD Role: %q", msg)
		if pd_required {
			log.Debug(ctx, "Set PD Role: PD is not supported by this servo, but is required.")
			return errors.Reason("set PD role: %q", msg).Err()
		}
		return nil
	}
	currentRole, err := servodGetString(ctx, servod, servodPdRoleCmd)
	if err != nil {
		log.Debug(ctx, "Set PD Role: could not determine current PD role")
		errors.Annotate(err, "set PD role").Err()
	}
	currentPDRole := PDRole{currentRole}
	if currentPDRole == role {
		log.Debug(ctx, "Set PD Role: PD role is already %q", role)
		return nil
	}
	if err := servod.Set(ctx, servodPdRoleCmd, role.role); err != nil {
		log.Debug(ctx, "Set PD Role: %q", err.Error())
		return errors.Annotate(err, "set PD role").Err()
	}
	return nil
}
