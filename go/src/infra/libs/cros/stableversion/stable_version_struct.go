// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"go.chromium.org/luci/common/errors"
)

// SVStruct a convenience container for stable version information
type SVStruct struct {
	CrOS     string
	Faft     string
	Firmware string
}

// Validate every field of the SVStruct
func (s *SVStruct) Validate() error {
	var merr errors.MultiError
	if err := ValidateCrOSVersion(s.CrOS); err != nil {
		merr = append(merr, err)
	}
	if err := ValidateFaftVersion(s.Faft); err != nil {
		merr = append(merr, err)
	}
	if err := ValidateFirmwareVersion(s.Firmware); err != nil {
		merr = append(merr, err)
	}
	if len(merr) != 0 {
		return merr
	}
	return nil
}

// ToMap converts a SVStruct to a map from string to string
// ToMap is intentionally minimal and doesn't check for validity first
func (s *SVStruct) ToMap() map[string]string {
	out := make(map[string]string, 3)
	out["cros"] = s.CrOS
	out["faft"] = s.Faft
	out["firmware"] = s.Firmware
	return out
}

// SVStructFromMap is the inverse operation of ToMap
// it always succeeds, unless the map is nil
func SVStructFromMap(m map[string]string) *SVStruct {
	out := &SVStruct{}
	out.CrOS = m["cros"]
	out.Faft = m["faft"]
	out.Firmware = m["firmware"]
	return out
}
