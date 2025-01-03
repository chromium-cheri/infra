// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package devicelabel

import (
	ufslabconfigpb "infra/unifiedfleet/api/v1/models/chromeos/lab"
)

const trueString = "True"
const falseString = "False"

func peripheralStateToBoolString(ps ufslabconfigpb.PeripheralState) string {
	if ps == ufslabconfigpb.PeripheralState_UNKNOWN || ps == ufslabconfigpb.PeripheralState_NOT_CONNECTED {
		return falseString
	}
	return trueString
}

var (
	hardwareStatePrefixLength = len("HARDWARE_")
	trrsTypePrefixLength      = len("TRRS_TYPE_")
)

func hardwareStateToSwarmingString(hs ufslabconfigpb.HardwareState) string {
	return hs.String()[hardwareStatePrefixLength:]
}

func trrsTypeToSwarmingString(t ufslabconfigpb.Chameleon_TRRSType) string {
	return t.String()[trrsTypePrefixLength:]
}

func boolToSwarmingString(b bool) string {
	if b {
		return trueString
	}
	return falseString
}

func cableToBoolString(cables []*ufslabconfigpb.Cable, targetType ufslabconfigpb.CableType) string {
	for _, c := range cables {
		switch c.GetType() {
		case targetType:
			return trueString
		}
	}
	return ""
}
