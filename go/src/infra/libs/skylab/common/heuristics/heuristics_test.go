// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package heuristics

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestLooksLikeSatlab tests the looks-like-satlab heuristic.
func TestLooksLikeSatlab(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  bool
	}{
		{
			name: "empty string",
			in:   "",
			out:  false,
		},
		{
			name: "satlab device",
			in:   "satlab-0XXXXXXXXX-host1",
			out:  true,
		},
		{
			name: "satlab infix is not valid",
			in:   "some-prefix-satlab-0XXXXXXXXX-host1",
			out:  false,
		},
		{
			name: "crossk prefix should be ignored",
			in:   "crossk-satlab-0XXXXXXXXX-host1",
			out:  true,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := LooksLikeSatlabDevice(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

// TestLooksLikeCrosskBotName tests identification of bots.
func TestLooksLikeCrosskBotName(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  bool
	}{
		{
			name: "empty string",
			in:   "",
			out:  false,
		},
		{
			name: "has prefix",
			in:   "crossk-a",
			out:  true,
		},
		{
			name: "no prefix",
			in:   "a",
			out:  false,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := LooksLikeCrosskBotName(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

// TestLooksLikeValidPool tests whether strings are correctly identified as being valid pools.
func TestLooksLikeValidPool(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  bool
	}{
		{
			name: "empty string",
			in:   "",
			out:  false,
		},
		{
			name: "has [",
			in:   "a[",
			out:  false,
		},
		{
			name: "valid identifier",
			in:   "valid_identifier4",
			out:  true,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := LooksLikeValidPool(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

// TestNormalizeTextualData tests valid and invalid complete IDs.
func TestNormalizeTextualData(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   string
		out  string
	}{
		{
			name: "empty string",
			in:   "",
			out:  "",
		},
		{
			name: "whitespace",
			in:   " ",
			out:  "",
		},
		{
			name: "mixed case data",
			in:   "Aa",
			out:  "aa",
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := NormalizeTextualData(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

// TestLooksLikeFieldMask checks whether strings look like field masks or not.
func TestLooksLikeFieldMask(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		out  bool
	}{
		{
			name: "empty",
			in:   "",
			out:  false,
		},
		{
			name: "a",
			in:   "a",
			out:  true,
		},
		{
			name: "A",
			in:   "A",
			out:  false,
		},
		{
			name: "number",
			in:   "3",
			out:  false,
		},
		{
			name: "underscore",
			in:   "invalid_field_mask",
			out:  false,
		},
		{
			name: "a6",
			in:   "a6",
			out:  true,
		},
		{
			name: "a6E8",
			in:   "a6E8",
			out:  true,
		},
		{
			name: "a6E8_aaaa",
			in:   "a6E8_aaaa",
			out:  false,
		},
		{
			name: "a6E8.aaaa",
			in:   "a6E8.aaaa",
			out:  true,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := LooksLikeFieldMask(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}

// TestIsMilestoneSignedInteger checks whether is milestone signed integer correctly classifies integers.
func TestIsMilestoneSignedInteger(t *testing.T) {
	cases := []struct {
		in  int64
		out bool
	}{
		{
			in:  -1,
			out: false,
		},
		{
			in:  0,
			out: true,
		},
		{
			in:  1,
			out: true,
		},
		{
			in:  2,
			out: true,
		},
		{
			in:  3,
			out: true,
		},
		{
			in:  -2 + 64*64*64,
			out: false,
		},
		{
			in:  -1 + 64*64*64,
			out: true,
		},
		{
			in:  64 * 64 * 64,
			out: true,
		},
		{
			in:  1 + 64*64*64,
			out: true,
		},
		{
			in:  2 + 64*64*64,
			out: false,
		},
		{
			in:  -2 + 100*100*100,
			out: false,
		},
		{
			in:  -1 + 100*100*100,
			out: true,
		},
		{
			in:  100 * 100 * 100,
			out: true,
		},
		{
			in:  1 + 100*100*100,
			out: true,
		},
		{
			in:  2 + 100*100*100,
			out: false,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(fmt.Sprintf("IsMilestoneSignedInteger(%d)", tt.in), func(t *testing.T) {
			t.Parallel()
			expected := tt.out
			actual := IsMilestoneSignedInteger(tt.in)
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff (-want +got): %s", diff)
			}
		})
	}
}
