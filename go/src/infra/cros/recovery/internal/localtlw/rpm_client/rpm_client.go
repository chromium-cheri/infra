// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package rpm_client wraps xmlrpc communications to rpm service.
package rpm_client

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/localtlw/xmlrpc"

	xmlrpc_value "go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
)

const (
	setPowerTimeout = time.Second * 60
	rpmServiceHost  = "chromeos-rpm-server.mtv.corp.google.com"
	rpmServicePort  = 9999
)

type PowerState string

const (
	PowerStateOn    PowerState = "ON"
	PowerStateOff   PowerState = "OFF"
	PowerStateCycle PowerState = "CYCLE"
)

type RPMPowerRequest struct {
	// Hostname of the DUT.
	Hostname string
	// Hostname of the RPM power unit, e.g. "chromeos6-row13_14-rack15-rpm2".
	PowerUnitHostname string
	// Name to locate a specific outlet from a RPM power unit, e.g. ".A7".
	PowerunitOutlet string
	// Hostname of hydra if the power unit is connected via a hydra.
	HydraHostname string
	// The expecting new state to set power to.
	NewState PowerState
}

// SetPowerViaRPM talk to RPM service via xmltpc to set power state based on a RPMPowerRequest.
func SetPowerViaRPM(ctx context.Context, req *RPMPowerRequest) error {
	if err := validateRequest(req); err != nil {
		return err
	}
	c := xmlrpc.New(rpmServiceHost, rpmServicePort)
	// We need to convert PowerState type back to string here as xmlrpc.NewValue cannot recognize the customized type during unpack.
	call := xmlrpc.NewCallTimeout("set_power_via_rpm", setPowerTimeout, req.Hostname, req.PowerUnitHostname, req.PowerunitOutlet, req.HydraHostname, string(req.NewState))
	result := &xmlrpc_value.Value{}
	err := c.Run(ctx, call, result)
	if err != nil {
		return errors.Annotate(err, "set power via rpm").Err()
	}
	if result.GetBoolean() {
		return nil
	} else {
		return errors.Reason("Failed to change outlet status for host: %s to state: %s.", req.Hostname, req.NewState).Err()
	}
}

// validateRequest validate args in a RPMPowerRequest.
func validateRequest(req *RPMPowerRequest) error {
	if req.Hostname == "" {
		return errors.Reason("Invalid RPMPowerRequest: Hostname cannot be empty.").Err()
	}
	if req.PowerUnitHostname == "" {
		return errors.Reason("Invalid RPMPowerRequest: PowerUnitHostname cannot be empty.").Err()
	}
	if req.PowerunitOutlet == "" {
		return errors.Reason("Invalid RPMPowerRequest: PowerUnitOutlet cannot be empty.").Err()
	}
	if req.NewState == "" {
		return errors.Reason("Invalid RPMPowerRequest: NewState cannot be empty.").Err()
	}
	if req.NewState != PowerStateOn && req.NewState != PowerStateOff && req.NewState != PowerStateCycle {
		return errors.Reason("Invalid RPMPowerRequest: Unkown NewState %s.", req.NewState).Err()
	}
	return nil
}
