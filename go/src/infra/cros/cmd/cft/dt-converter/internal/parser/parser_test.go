// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package parser

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"go.chromium.org/infra/cros/cmd/cft/dt-converter/internal/runner"
)

func TestParseArgs(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name       string
		args       []string
		wantErr    bool
		wantRunner runner.Runner
	}

	testCases := []testCase{
		{
			name:       "help command",
			args:       []string{"dt-converter", "help"},
			wantErr:    false,
			wantRunner: &runner.HelpCommand{},
		},
		{
			name:    "run command with valid args",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-lsnexus", "nexus1", "-mode", "tf", "-labservice", "testlab:123"},
			wantErr: false,
		},
		{
			name:    "run command with multiple units and lsnexuses",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-unit", "unit2", "-lsnexus", "nexus1", "-lsnexus", "nexus2", "-mode", "tf", "-mode", "mh", "-labservice", "testlab:123"},
			wantErr: false,
		},
		{
			name:    "run command with missing unit",
			args:    []string{"dt-converter", "run", "-lsnexus", "nexus1", "-mode", "tf", "-labservice", "testlab:123"},
			wantErr: true,
		},
		{
			name:    "run command with missing mode",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-lsnexus", "nexus1", "-labservice", "testlab:123"},
			wantErr: true,
		},
		{
			name:    "run command with missing labservice",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-lsnexus", "nexus1", "-mode", "tf"},
			wantErr: true,
		},
		{
			name:    "run command with only unit and mode",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-mode", "tf", "-labservice", "testlab:123"},
			wantErr: false,
		},
		{
			name:    "run command with only unit and mode and multiple modes",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-mode", "tf", "-mode", "mh", "-labservice", "testlab:123"},
			wantErr: false,
		},
		{
			name:    "run command with unit and mode and no lsnexus",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-mode", "tf", "-labservice", "testlab:123"},
			wantErr: false,
		},
		{
			name:    "run command with invalid labservice",
			args:    []string{"dt-converter", "run", "-unit", "unit1", "-mode", "tf", "-labservice", "testlab"},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := ParseArgs(tc.args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ParseArgs() error = %v, wantErr %v", err, tc.wantErr)
			}

			if tc.wantRunner != nil {
				if !cmp.Equal(r, tc.wantRunner, cmp.AllowUnexported(runner.RunCommand{})) {
					t.Errorf("ParseArgs() = %v, want %v", r, tc.wantRunner)
				}
			}
		})
	}
}
