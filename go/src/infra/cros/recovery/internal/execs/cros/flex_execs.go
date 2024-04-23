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

// flexAMTPresent returns true if Intel AMT (vPro) is present.
func flexAMTPresent(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Checking if AMT is present on the DUT")
	if client.AMTPresent() == false {
		return errors.Reason("AMT is not present on the DUT").Err()
	}
	return nil
}

// flexAMTPowerOff powers the DUT off using Intel AMT (vPro).
func flexAMTPowerOff(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Powering-off the DUT via AMT")
	err := client.PowerOff()
	if err != nil {
		return errors.Reason("Failed to power-off the DUT via AMT").Err()
	}
	return nil
}

// flexAMTPowerOn powers the DUT on using Intel AMT (vPro).
func flexAMTPowerOn(ctx context.Context, info *execs.ExecInfo) error {
	log.Infof(ctx, "Powering-on the DUT via AMT")
	err := client.PowerOn()
	if err != nil {
		return errors.Reason("Failed to power-on the DUT via AMT").Err()
	}
	return nil
}

var client flex.AMTClient

func init() {
	//TODO(josephsussman): Get these from somewhere else.
	client = flex.NewAMTClient("192.168.231.218", "admin", "P@ssword1")

	execs.Register("cros_flex_amt_present", flexAMTPresent)
	execs.Register("cros_flex_amt_power_off", flexAMTPowerOff)
	execs.Register("cros_flex_amt_power_on", flexAMTPowerOn)
}
