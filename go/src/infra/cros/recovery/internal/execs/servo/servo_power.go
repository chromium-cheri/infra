// Copyright 2022 The Chromium OS Authors. All rights reserved.  Use
// of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/log"
)

// servoServodCheckAndSetPdRoleToSink sets the power-delivery role for
// servo to sink, if the power-delivery control is supported by
// servod.
func servoServodCheckAndSetPdRoleToSink(ctx context.Context, servod components.Servod) error {
	if err := servoServodCheckAndSetPdRole(ctx, servod, servodPdRoleValueSnk); err != nil {
		return errors.Annotate(err, "servo servod check and set PD role to sink").Err()
	}
	return nil
}

// servoServodCheckAndSetPdRoleToSource sets the power-delivery role
// for servo to source, if the power-delivery control is supported by
// servod.
func servoServodCheckAndSetPdRoleToSource(ctx context.Context, servod components.Servod) error {
	if err := servoServodCheckAndSetPdRole(ctx, servod, servodPdRoleValueSrc); err != nil {
		return errors.Annotate(err, "servo servod check and set PD role to source").Err()
	}
	return nil
}

// servoServodCheckAndSetPdRole sets the power-delivery role for servo
// to the passed role-value if the power-delivery control is supported
// by servod.
//
// It is not an error condition if the power-delivery control is not
// supported.
func servoServodCheckAndSetPdRole(ctx context.Context, servod components.Servod, role string) error {
	if err := servod.Has(ctx, servodPdRoleCmd); err != nil {
		log.Info(ctx, "Servo Servod Check And Set PD Role: control %q is not supported,", servodPdRoleCmd)
		return nil
	}
	currentPDRole, err := servodGetString(ctx, servod, servodPdRoleCmd)
	if err != nil {
		log.Debug(ctx, "Servo Servod Check And Set PD Role: could not determine current PD role")
		errors.Annotate(err, "servo servod check and set PD role").Err()
	}
	if currentPDRole == servodPdRoleValueSnk {
		log.Debug(ctx, "Servo Servod Check And Set PD Role: PD rols is already %q", servodPdRoleValueSnk)
		return nil
	}
	if err := servod.Set(ctx, servodPdRoleCmd, servodPdRoleValueSnk); err != nil {
		log.Debug(ctx, "Servo Servod Check And Set PD Role: %q", err.Error())
		return errors.Annotate(err, "servo servod check and set PD role").Err()
	}
	return nil
}
