// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"infra/cros/cmd/satlab/internal/parse"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestGetFlagDecision tests that a non-rejected flag is kept.
func TestGetFlagDecision(t *testing.T) {
	t.Parallel()
	decision := getFlagDecision(
		"a",
		Keep,
		map[string]Decision{
			"b": Reject,
		},
	)
	if decision != Keep {
		t.Errorf("bad decision: %d", decision)
	}
}

// TestMakeShivasCommandForAddDut tests the expansion of a shivas command for "satlab add dut ...".
func TestMakeShivasCommandForAddDut(t *testing.T) {
	t.Parallel()
	expected := []string{
		"/usr/local/bin/shivas",
		"add",
		"dut",
		"-name",
		"satlab1-host1",
		"-namespace",
		"os",
	}
	args, err := MakeShivasCommand(&ShivasParams{
		ServiceAccountJson: "",
		Command: &parse.CommandParseResult{
			Command:      []string{"add", "dut"},
			NullaryFlags: nil,
			Flags: map[string]string{
				"name":      "host1",
				"namespace": "os",
			},
		},
		DefaultDecision: Keep,
		RetainFlag:      nil,
		PrefixFlags: map[string]string{
			"name": "satlab1",
		},
	})
	if err != nil {
		t.Errorf("error making shivas command: %s", err)
	}
	if diff := cmp.Diff(expected, args); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}

// TestMakeShivasCommandForAddRack tests the expansion of shivas command for "satlab add rack...".
func TestMakeShivasCommandForAddRack(t *testing.T) {
	t.Parallel()
	expected := []string{
		"/usr/local/bin/shivas",
		"add",
		"rack",
		"-name",
		"satlab1-rack",
		"-namespace",
		"os",
	}
	args, err := MakeShivasCommand(&ShivasParams{
		ServiceAccountJson: "",
		Command: &parse.CommandParseResult{
			Command:      []string{"add", "rack"},
			NullaryFlags: nil,
			Flags: map[string]string{
				"rack":      "host1",
				"namespace": "os",
			},
		},
		DefaultDecision: Reject,
		RetainFlag: map[string]Decision{
			"namespace": Keep,
		},
		PrefixFlags: map[string]string{
			"name": "satlab1",
		},
		InsertedFlags: map[string]string{
			"name": "rack",
		},
	})
	if err != nil {
		t.Errorf("error making shivas command: %s", err)
	}
	if diff := cmp.Diff(expected, args); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}

// TestMakeShivasCommandForGetDut tests the expansion of a shivas command for "satlab get dut ...".
func TestMakeShivasCommandForGetDut(t *testing.T) {
	t.Parallel()
	expected := []string{
		"/usr/local/bin/shivas",
		"get",
		"dut",
		"-namespace",
		"os",
		"satlab1-host1",
	}
	args, err := MakeShivasCommand(&ShivasParams{
		ServiceAccountJson: "",
		Command: &parse.CommandParseResult{
			Command:        []string{"get", "dut"},
			NullaryFlags:   nil,
			Flags:          nil,
			PositionalArgs: []string{"host1"},
		},
		DefaultDecision: Reject,
		PrefixPositionalArgs: map[int]string{
			0: "satlab1",
		},
		// TODO(gregorynisbe): have a real namespace setting that
		// defaults to os.
		InsertedFlags: map[string]string{
			"namespace": "os",
		},
	})
	if err != nil {
		t.Errorf("error making shivas command: %s", err)
	}
	if diff := cmp.Diff(expected, args); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
