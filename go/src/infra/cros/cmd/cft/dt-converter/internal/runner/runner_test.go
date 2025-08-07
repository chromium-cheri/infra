// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package runner

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewRunCommand(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		units     []string
		lsnexuses []string
		modes     []string
		want      *RunCommand
	}

	testCases := []testCase{
		{
			name:      "valid input",
			units:     []string{"unit1", "unit2"},
			lsnexuses: []string{"lsnexus1", "lsnexus2"},
			modes:     []string{"tf", "mh"},
			want: &RunCommand{
				Units:     []string{"unit1", "unit2"},
				LSNexuses: []string{"lsnexus1", "lsnexus2"},
				Modes:     []string{"tf", "mh"},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := NewRunCommand(tc.units, tc.lsnexuses, tc.modes)
			if !cmp.Equal(r, tc.want) {
				t.Errorf("NewRunCommand() = %v, want %v", r, tc.want)
			}
		})
	}
}

func TestRunCommand_Run(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		runner  *RunCommand
		wantErr bool
	}

	testCases := []testCase{
		{
			name: "valid run",
			runner: &RunCommand{
				Units:     []string{"unit1", "unit2"},
				LSNexuses: []string{"lsnexus1", "lsnexus2"},
				Modes:     []string{"tf", "mh"},
			},
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.runner.Run(context.Background())
			if (err != nil) != tc.wantErr {
				t.Errorf("Run() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}

}

func TestNewHelpCommand(t *testing.T) {
	t.Parallel()

	r := NewHelpCommand()
	if r == nil {
		t.Errorf("NewHelpCommand() = nil, want non-nil")
	}
}

func TestHelpCommand_Run(t *testing.T) {
	t.Parallel()

	r := NewHelpCommand()
	err := r.Run(context.Background())
	if err != nil {
		t.Errorf("Run() error = %v, want nil", err)
	}
}
