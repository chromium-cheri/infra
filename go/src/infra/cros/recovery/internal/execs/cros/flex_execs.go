// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/execs/cros/flex"
	"infra/cros/recovery/internal/log"
)

// flexAMTPowerOff powers the DUT off using Intel AMT (vPro).
func flexAMTPowerOff(ctx context.Context, info *execs.ExecInfo) error {
	//TODO(josephsussman): Get these from somewhere else.
	ipaddr := "192.168.231.218"
	//TODO(josephsussman): Only create the client once.
	c := flex.NewAMTClient(ipaddr, "admin", "P@ssword1")
	log.Infof(ctx, "Powering-off the DUT via AMT using IP: %s", ipaddr)
	err := c.PowerOff(ctx)
	if err != nil {
		return errors.Reason("Failed to power-off the DUT via AMT").Err()
	}
	return nil
}

// flexAMTPowerOn powers the DUT on using Intel AMT (vPro).
func flexAMTPowerOn(ctx context.Context, info *execs.ExecInfo) error {
	//TODO(josephsussman): Get these from somewhere else.
	ipaddr := "192.168.231.218"
	c := flex.NewAMTClient(ipaddr, "admin", "P@ssword1")
	log.Infof(ctx, "Powering-on the DUT via AMT using IP: %s", ipaddr)
	err := c.PowerOn(ctx)
	if err != nil {
		return errors.Reason("Failed to power-on the DUT via AMT").Err()
	}
	return nil
}

// TODO(josephsussman): Implement an exec that can be used to detect whether or
// not AMT is available, so we can make an action that other AMT-enabled steps
// depend on.

func init() {
	execs.Register("cros_flex_amt_power_off", flexAMTPowerOff)
	execs.Register("cros_flex_amt_power_on", flexAMTPowerOn)
}
