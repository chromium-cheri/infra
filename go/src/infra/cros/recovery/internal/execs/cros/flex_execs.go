// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros/flex"
	"infra/cros/recovery/internal/log"
)

// flexAMTReboot power-cycles the DUT using Intel AMT (vPro).
func flexAMTReboot(ctx context.Context, info *execs.ExecInfo) error {
	//TODO(josephsussman): Get these from somewhere else.
	ipaddr := "192.168.231.218"
	c := flex.NewAMTClient(ipaddr, "admin", "P@ssword123")
	log.Infof(ctx, "Power-cycling DUT via AMT using IP: %s", ipaddr)
	c.PowerCycle()
	return nil
}

func init() {
	execs.Register("cros_flex_amt_reboot", auditBatteryExec)
}
