// Copyright 2019 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package stableversion

import (
	"testing"
)

func TestValidateCrOSVersion(t *testing.T) {
	good := func(s string) {
		if err := ValidateCrOSVersion(s); err != nil {
			t.Errorf("expected `%s' to be good (%s)", s, err)
		}
	}
	bad := func(s string) {
		if ValidateCrOSVersion(s) == nil {
			t.Errorf("expected `%s' to be bad", s)
		}
	}
	bad("")
	good("R1-2.3.4")
	bad("a-firmware/R1-2.3.4")
	bad("octopus-firmware/R72-11297.75.0")
	bad("Google_Rammus.11275.41.0")
}

func TestSerializeCrOSVersion(t *testing.T) {
	out := SerializeCrOSVersion(1, 2, 3, 4)
	if out != "R1-2.3.4" {
		t.Errorf("expected: R1-2.3.4 got:%s", out)
	}
}

func TestParseCrOSVersion(t *testing.T) {
	release, tip, branch, branchBranch, err := ParseCrOSVersion("R1-2.3.4")
	if err != nil {
		t.Errorf("expected R1-2.3.4 to parse: %s", err)
	} else {
		if release != 1 {
			t.Errorf("expected: 1 got: %d", release)
		}
		if tip != 2 {
			t.Errorf("expected: 2 got: %d", tip)
		}
		if branch != 3 {
			t.Errorf("expected: 3 got: %d", branch)
		}
		if branchBranch != 4 {
			t.Errorf("expected: 4 got: %d", branchBranch)
		}
	}
}

func TestValidateFirmwareVersion(t *testing.T) {
	good := func(s string) {
		if err := ValidateFirmwareVersion(s); err != nil {
			t.Errorf("expected `%s' to be good (%s)", s, err)
		}
	}
	bad := func(s string) {
		if ValidateFirmwareVersion(s) == nil {
			t.Errorf("expected `%s' to be bad", s)
		}
	}
	bad("")
	bad("R1-2.3.4")
	good("a-firmware/R1-2.3.4")
	good("octopus-firmware/R72-11297.75.0")
	bad("Google_Rammus.11275.41.0")
}

func TestSerializeFirmwareVersion(t *testing.T) {
	out := SerializeFirmwareVersion("a", 1, 2, 3, 4)
	if out != "a-firmware/R1-2.3.4" {
		t.Errorf("expected: R1-2.3.4 got:%s", out)
	}
}

func TestParseFirmwareVersion(t *testing.T) {
	platform, release, tip, branch, branchBranch, err := ParseFirmwareVersion("a-firmware/R1-2.3.4")
	if err != nil {
		t.Errorf("expected a-firmware/R1-2.3.4 to parse: %s", err)
	} else {
		if platform != "a" {
			t.Errorf(`expected: "a" got: %s`, platform)
		}
		if release != 1 {
			t.Errorf("expected: 1 got: %d", release)
		}
		if tip != 2 {
			t.Errorf("expected: 2 got: %d", tip)
		}
		if branch != 3 {
			t.Errorf("expected: 3 got: %d", branch)
		}
		if branchBranch != 4 {
			t.Errorf("expected: 4 got: %d", branchBranch)
		}
	}
}

func TestValidateRWFirmwareVersion(t *testing.T) {
	good := func(s string) {
		if err := ValidateRWFirmwareVersion(s); err != nil {
			t.Errorf("expected `%s' to be good (%s)", s, err)
		}
	}
	bad := func(s string) {
		if ValidateRWFirmwareVersion(s) == nil {
			t.Errorf("expected `%s' to be bad", s)
		}
	}
	bad("")
	bad("R1-2.3.4")
	bad("a-firmware/R1-2.3.4")
	bad("octopus-firmware/R72-11297.75.0")
	good("Google_Rammus.11275.41.0")
}

func TestSerializeRWFirmwareVersion(t *testing.T) {
	out := SerializeRWFirmwareVersion("Google", "Rammus", 11275, 41, 0)
	if out != "Google_Rammus.11275.41.0" {
		t.Errorf("expected: R1-2.3.4 got:%s", out)
	}
}

func TestParseRWFirmwareVersion(t *testing.T) {
	company, platform, tip, branch, branchBranch, err := ParseRWFirmwareVersion("Google_Rammus.11275.41.0")
	if err != nil {
		t.Errorf("expected Google_Rammus.11275.41.0 to parse: %s", err)
	} else {
		if company != "Google" {
			t.Errorf(`expected: "Google" got: %s`, platform)
		}
		if platform != "Rammus" {
			t.Errorf(`expected: "Rammus" got: %s`, platform)
		}
		if tip != 11275 {
			t.Errorf("expected: 11275 got: %d", tip)
		}
		if branch != 41 {
			t.Errorf("expected: 41 got: %d", branch)
		}
		if branchBranch != 0 {
			t.Errorf("expected: 0 got: %d", branchBranch)
		}
	}
}
