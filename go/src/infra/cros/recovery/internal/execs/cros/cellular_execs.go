// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cros

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/components"
	"infra/cros/recovery/internal/execs"
	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
)

const (
	cellularDetectCmd              = "mmcli -m a -J"
	cellularExpectedCmd            = "cros_config /modem firmware-variant"
	cellularCmdTimeout             = 5 * time.Second
	cellularCmdDelay               = 2 * time.Second
	cellularDetectTimeout          = 120 * time.Second
	cellularLogTag                 = "audit cellular"
	cellularDefaultConnectionState = "UNKNOWN"
)

func init() {
	execs.Register("cros_audit_cellular", auditCellularExec)
}

// auditCellular will validate cellular modem and connectivity state.
func auditCellularExec(ctx context.Context, info *execs.ExecInfo) error {
	cellular := info.GetChromeos().GetCellular()
	if cellular == nil {
		return errors.Reason("%s: data is not present in dut info", cellularLogTag).Err()
	}

	log.Infof(ctx, "initial cellular modem state: %s", cellular.ModemState)
	log.Infof(ctx, "initial cellular connection state: %s", cellular.ConnectionState)
	defer func() {
		log.Infof(ctx, "final cellular modem state: %s", cellular.ModemState)
		log.Infof(ctx, "final cellular connection state: %s", cellular.ConnectionState)
	}()

	expected := isCellularExpected(ctx, info.DefaultRunner())
	// if no cellular is expected then set timeout to be much lower otherwise we will add
	// ~2 minutes to every repair even ones that doesn't require a modem
	timeout := cellularDetectTimeout
	if !expected {
		timeout = 15 * time.Second
	}

	cellular.ConnectionState = cellularDefaultConnectionState

	// poll for detectTimeout for the modem to be exported
	detectCtx, cancel := context.WithDeadline(ctx, time.Now().Add(timeout))
	defer cancel()
	modemInfo, err := getModemInfo(detectCtx, info.DefaultRunner())
	if err == nil {
		// found modem, try to get connection status
		if modemInfo.Modem.Generic != nil && modemInfo.Modem.Generic.State != "" {
			cellular.ConnectionState = strings.ToUpper(modemInfo.Modem.Generic.State)
		}
		cellular.ModemState = tlw.HardwareState_HARDWARE_NORMAL
		return nil
	}

	if execs.SSHErrorInternal.In(err) || execs.SSHErrorCLINotFound.In(err) {
		// failed due to ssh errors
		cellular.ModemState = tlw.HardwareState_HARDWARE_UNSPECIFIED
	} else if expected {
		// no modem detected but was expected by setup info
		// then we set needs_replacement as it is probably a hardware issue.
		cellular.ModemState = tlw.HardwareState_HARDWARE_NEED_REPLACEMENT
	} else {
		// no modem detected but it's not required for this DUT
		cellular.ModemState = tlw.HardwareState_HARDWARE_NOT_DETECTED
	}

	return errors.Annotate(err, cellularLogTag).Err()
}

// isCellularExpected returns true if cellular modem should exist on the DUT.
func isCellularExpected(ctx context.Context, runner components.Runner) bool {
	if _, err := runner(ctx, cellularCmdTimeout, cellularExpectedCmd); err != nil {
		return false
	}
	return true
}

// modemInfo is a simplified version of the JSON output from ModemManager to get the modem connection state information
type modemInfo struct {
	Modem *struct {
		Generic *struct {
			State string `state:"callbox,omitempty"`
		} `json:"generic,omitempty"`
	} `modem:"modem,omitempty"`
}

func parseModemInfo(ctx context.Context, output string) (*modemInfo, error) {
	properties := &modemInfo{}
	if err := json.Unmarshal([]byte(output), properties); err != nil {
		return nil, err
	}
	return properties, nil
}

// getModemInfo polls for a modem to appear on the DUT.
func getModemInfo(ctx context.Context, runner components.Runner) (*modemInfo, error) {
	var lastError error
	for {
		output, err := runner(ctx, cellularCmdTimeout, cellularDetectCmd)
		if err == nil {
			if modem, err := parseModemInfo(ctx, output); err == nil && modem.Modem != nil {
				return modem, nil
			}
		}

		if lastError == nil || ctx.Err() == nil {
			lastError = err
		}

		select {
		case <-time.After(cellularCmdDelay):
		case <-ctx.Done():
			if lastError == nil {
				lastError = ctx.Err()
			}
			// if ctx is done then error will always be non-nil so there is no risk of not returning an error
			return nil, lastError
		}
	}
}
