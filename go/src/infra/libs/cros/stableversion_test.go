// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// example firmware version strings:
//
// octopus-firmware/R72-11297.75.0
// Google_Rammus.11275.41.0
// R76-12239.46.5
// kalista-firmware/R73-11343.22.0

// fields:
// tip_build
// branch_build
// branch_branch_build

// firmware / rw-firmware / OS

package stableversion

import (
	"testing"
)

func TestValidateCrOSVersion(t *testing.T) {
	if ValidateCrOSVersion(nil) == nil {
		t.Errorf("nil is invalid")
	}
	if ValidateCrOSVersion(&CrOSVersion{}) == nil {
		t.Errorf("&CrOSVersion{} should not be a valid version")
	}
	if ValidateCrOSVersion(&CrOSVersion{1, -1, -1, -1}) == nil {
		t.Errorf("&CrOSVersion{1,-1,-1,-1} is invalid")
	}
	if ValidateCrOSVersion(&CrOSVersion{1, 1, -1, -1}) == nil {
		t.Errorf("&CrOSVersion{1,1,-1,-1} is invalid")
	}
	if ValidateCrOSVersion(&CrOSVersion{1, 1, -1, -1}) == nil {
		t.Errorf("&CrOSVersion{1,1,-1,-1} is invalid")
	}
	if ValidateCrOSVersion(&CrOSVersion{1, 1, 1, -1}) == nil {
		t.Errorf("&CrOSVersion{1,1,1,-1} is invalid")
	}
	if ValidateCrOSVersion(&CrOSVersion{1, 1, 1, 1}) != nil {
		t.Errorf("&CrOSVersion{1,1,1,1} is valid")
	}
}

func TestSerializeCrOSVersion(t *testing.T) {
	out, err := SerializeCrOSVersion(&CrOSVersion{1, 2, 3, 4})
	if err != nil {
		t.Errorf("&CrOSVersion{1,2,3,4} should serialize")
	}
	if out != "R1-2.3.4" {
		t.Errorf("expected: R1-2.3.4 got:%s", out)
	}
	if _, err := SerializeCrOSVersion(&CrOSVersion{1, -1, -1, -1}); err == nil {
		t.Errorf("&CrOSVersion{1,-1,-1,-1} is invalid")
	}
}

func TestParseCrOSVersion(t *testing.T) {
	parsed, err := ParseCrOSVersion("R1-2.3.4")
	if err != nil {
		t.Errorf("expected R1-2.3.4 to parse: %s", err)
	}
	if parsed != nil {
		if parsed.Release != 1 {
			t.Errorf("expected: 1 got: %d", parsed.Release)
		}
		if parsed.TipBuild != 2 {
			t.Errorf("expected: 2 got: %d", parsed.TipBuild)
		}
		if parsed.BranchBuild != 3 {
			t.Errorf("expected: 3 got: %d", parsed.BranchBuild)
		}
		if parsed.BranchBranchBuild != 4 {
			t.Errorf("expected: 4 got: %d", parsed.BranchBranchBuild)
		}
	} else {
		t.Errorf("parsed should not be nil")
	}
}

func TestValidateFirmwareVersion(t *testing.T) {
	if ValidateFirmwareVersion(nil) == nil {
		t.Errorf("ValidateFirmwareVersion(nil) should be an error")
	}
	if ValidateFirmwareVersion(&FirmwareVersion{}) == nil {
		t.Errorf("&FirmwareVersion{} should not be valid")
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"", -1, -1, -1, -1}) == nil {
		t.Errorf(`&FirmwareVersion{"",-1,-1,-1,-1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"", 1, 1, 1, 1}) == nil {
		t.Errorf(`&FirmwareVersion{"",1,1,1,1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"a", -1, 1, 1, 1}) == nil {
		t.Errorf(`&FirmwareVersion{"a",-1,1,1,1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"a", 1, -1, 1, 1}) == nil {
		t.Errorf(`&FirmwareVersion{"a",1,-1,1,1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"a", 1, 1, -1, 1}) == nil {
		t.Errorf(`&FirmwareVersion{"a",1,1,-1,1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"a", 1, 1, 1, -1}) == nil {
		t.Errorf(`&FirmwareVersion{"a",1,1,1,-1} should not be valid`)
	}
	if ValidateFirmwareVersion(&FirmwareVersion{"a", 1, 1, 1, 1}) != nil {
		t.Errorf(`&FirmwareVersion{"a",1,1,1,1} should be valid`)
	}
}

func TestSerializeFirmwareVersion(t *testing.T) {
	// test using real example
	// octopus-firmware/R72-11297.75.0
	out, err := SerializeFirmwareVersion(&FirmwareVersion{"octopus", 72, 11297, 75, 0})
	if err != nil {
		t.Errorf(`&FirmwareVersion{"octopus", 72, 11297, 75, 0} should serialize`)
	}
	if out != "octopus-firmware/R72-11297.75.0" {
		t.Errorf(`expected: octopus-firmware/R72-11297.75.0 got:%s`, out)
	}
	if _, err := SerializeFirmwareVersion(&FirmwareVersion{"", -1, -1, -1, -1}); err == nil {
		t.Errorf(`&FirmwareVersion{"",-1,-1,-1,-1} is invalid`)
	}
}

func TestParseFirmwareVersion(t *testing.T) {
	// test using real example
	// octopus-firmware/R72-11297.75.0
	parsed, err := ParseFirmwareVersion("octopus-firmware/R72-11297.75.0")
	if err != nil {
		t.Errorf("expected octopus-firmware/R72-11297.75.0 to parse: %s", err)
	}
	if parsed != nil {
		if parsed.Platform != "octopus" {
			t.Errorf(`expected: "octopus" got: %s`, parsed.Platform)
		}
		if parsed.Release != 72 {
			t.Errorf("expected: 72 got: %d", parsed.Release)
		}
		if parsed.TipBuild != 11297 {
			t.Errorf("expected: 12297 got: %d", parsed.TipBuild)
		}
		if parsed.BranchBuild != 75 {
			t.Errorf("expected: 75 got: %d", parsed.BranchBuild)
		}
		if parsed.BranchBranchBuild != 0 {
			t.Errorf("expected: 0 got: %d", parsed.BranchBranchBuild)
		}
	} else {
		t.Errorf("parsed should not be nil")
	}
}

func TestValidateRWFirmwareVersion(t *testing.T) {
	if ValidateRWFirmwareVersion(nil) == nil {
		t.Errorf("ValidateFirmwareVersion(nil) should be an error")
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{}) == nil {
		t.Errorf("&RWFirmwareVersion{} should not be valid")
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"", "a", 1, 1, 1}) == nil {
		t.Errorf(`&RWFirmwareVersion{"","a",1,1,1} should not be valid`)
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"a", "", 1, 1, 1}) == nil {
		t.Errorf(`&RWFirmwareVersion{"a","",1,1,1} should not be valid`)
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"a", "a", -1, 1, 1}) == nil {
		t.Errorf(`&RWFirmwareVersion{"a","a",-1,1,1} should not be valid`)
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"a", "a", 1, -1, 1}) == nil {
		t.Errorf(`&RWFirmwareVersion{"a","a",1,-1,1} should not be valid`)
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"a", "a", 1, 1, -1}) == nil {
		t.Errorf(`&RWFirmwareVersion{"a","a",1,1,-1} should not be valid`)
	}
	if ValidateRWFirmwareVersion(&RWFirmwareVersion{"a", "a", 1, 1, 1}) != nil {
		t.Errorf(`&RWFirmwareVersion{"a","a",1,1,1} should be valid`)
	}
}

func TestSerializeRWFirmwareVersion(t *testing.T) {
	// test using real example
	// octopus-firmware/R72-11297.75.0
	out, err := SerializeFirmwareVersion(&FirmwareVersion{"octopus", 72, 11297, 75, 0})
	if err != nil {
		t.Errorf(`&FirmwareVersion{"octopus", 72, 11297, 75, 0} should serialize`)
	}
	if out != "octopus-firmware/R72-11297.75.0" {
		t.Errorf(`expected: octopus-firmware/R72-11297.75.0 got:%s`, out)
	}
	if _, err := SerializeFirmwareVersion(&FirmwareVersion{"", -1, -1, -1, -1}); err == nil {
		t.Errorf(`&FirmwareVersion{"",-1,-1,-1,-1} is invalid`)
	}
}

func TestParseRWFirmwareVersion(t *testing.T) {
	// test using real example
	// Google_Rammus.11275.41.0
	parsed, err := ParseRWFirmwareVersion("Google_Rammus.11275.41.0")
	if err != nil {
		t.Errorf("expected Google_Rammus.11275.41.0 to parse: %s", err)
	}
	if parsed != nil {
		if parsed.Company != "Google" {
			t.Errorf(`expected: "Google" got: %s`, parsed.Company)
		}
		if parsed.Platform != "Rammus" {
			t.Errorf(`expected: "Rammus" got: %s`, parsed.Platform)
		}
		if parsed.TipBuild != 11275 {
			t.Errorf("expected: 11275 got: %d", parsed.TipBuild)
		}
		if parsed.BranchBuild != 41 {
			t.Errorf("expected: 41 got: %d", parsed.BranchBuild)
		}
		if parsed.BranchBranchBuild != 0 {
			t.Errorf("expected: 0 got: %d", parsed.BranchBranchBuild)
		}
	} else {
		t.Errorf("parsed should not be nil")
	}
}
