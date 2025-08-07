// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package device implements utilities to extract device information.
package duts

import (
	"fmt"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// ExtractSerials extracts serial information of devices.
func ExtractSerials(devices []*labapi.Dut) ([]string, error) {
	var serials []string
	for _, device := range devices {
		serial, err := extractSerial(device)
		if err != nil {
			return nil, fmt.Errorf("failed to get serial information from companion dut: %w", err)
		}
		if serial != "" {
			serials = append(serials, serial)
		}
	}
	return serials, nil
}

// extractSerial extract the serial information of a dut.
func extractSerial(dut *labapi.Dut) (string, error) {
	if dut.GetDevboard() != nil {
		// Ignore DUT address if the devboard server is set.
		return "", nil
	}
	if dut.GetAndroid() != nil {
		return dut.GetAndroid().GetSerialNumber(), nil
	}
	crosSSH := dut.GetChromeos().GetSsh()
	if crosSSH == nil {
		return "", fmt.Errorf("DUT does not have end point information: %v", dut)
	}
	// TODO: need to figure out to handle none non-default port.
	// Currently, we assume chromeos device serial is always <ip>:5555.
	return fmt.Sprintf("%s:5555", crosSSH.Address), nil
}
