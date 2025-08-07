// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewConverter(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		units     []string
		lsnexuses []string
		mode      string
		want      *Converter
	}

	testCases := []testCase{
		{
			name:      "valid input",
			units:     []string{"unit1", "unit2"},
			lsnexuses: []string{"lsnexus1", "lsnexus2"},
			mode:      "tf",
			want: &Converter{
				Units:     []string{"unit1", "unit2"},
				LSNexuses: []string{"lsnexus1", "lsnexus2"},
				Mode:      "tf",
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := New(tc.units, tc.lsnexuses, tc.mode)
			if !cmp.Equal(r, tc.want) {
				t.Errorf("New() = %v, want %v", r, tc.want)
			}
		})
	}
}

func TestConverter_Run(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		conv    *Converter
		wantErr bool
	}

	testCases := []testCase{
		{
			name: "valid run",
			conv: &Converter{
				Units:     []string{"unit1", "unit2"},
				LSNexuses: []string{"lsnexus1", "lsnexus2"},
				Mode:      "tf",
			},
			wantErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.conv.Run(context.Background())
			if (err != nil) != tc.wantErr {
				t.Errorf("Run() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
