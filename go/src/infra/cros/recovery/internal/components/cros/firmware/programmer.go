// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package firmware

import (
	"context"
	"fmt"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/components/servo"
	"infra/cros/recovery/logger"
)

type Programmer interface {
	ProgramEC(ctx context.Context, imagePath string) error
	ProgramAP(ctx context.Context, imagePath, gbbHex string) error
}

func NewProgrammer(ctx context.Context, run components.Runner, servod components.Servod, log logger.Logger) (Programmer, error) {
	var st *servo.ServoType
	if stv, err := servod.Get(ctx, "servo_type"); err != nil {
		return nil, errors.Annotate(err, "new programmer").Err()
	} else {
		st = servo.NewServoType(fmt.Sprint(stv))
	}
	if st.IsV3() || st.IsV4() {
		p := &v3Programmer{
			run:    run,
			servod: servod,
			log:    log,

			servoType: st,
		}
		return p, nil
	}
	return nil, errors.Reason("new programmer: servo-type %s not supported", st).Err()
}
