// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package filterexp

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestParse tests parsing filter expressions into anded-together lists of expressions.
func TestParse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		input    string
		output   []Expression
		hasError bool
	}{
		{
			"empty should be no-op",
			"",
			nil,
			false,
		},
		{
			"single comparison",
			"a > b",
			[]Expression{NewCall(
				"_>_",
				NewIdentifier("a"),
				NewIdentifier("b"),
			)},
			false,
		},
		{
			"multiple comparison",
			"a > b && c < d",
			[]Expression{
				NewCall(
					"_>_",
					NewIdentifier("a"),
					NewIdentifier("b"),
				),
				NewCall(
					"_<_",
					NewIdentifier("c"),
					NewIdentifier("d"),
				),
			},
			false,
		},
		{
			"parse error",
			"a >",
			nil,
			true,
		},
		{
			`valid (a && b) && c comparison`,
			`(a == "A" && b == "B") && c == "C"`,
			[]Expression{
				NewCall(
					"_==_",
					NewIdentifier("a"),
					NewConstant("A"),
				),
				NewCall(
					"_==_",
					NewIdentifier("b"),
					NewConstant("B"),
				),
				NewCall(
					"_==_",
					NewIdentifier("c"),
					NewConstant("C"),
				),
			},
			false,
		},
		{
			`valid (a && b) && (c && (d && e)) comparison`,
			`(a == "A" && b == "B") && (c == "C" && (d == "D") && (e == "E"))`,
			[]Expression{
				NewCall(
					"_==_",
					NewIdentifier("a"),
					NewConstant("A"),
				),
				NewCall(
					"_==_",
					NewIdentifier("b"),
					NewConstant("B"),
				),
				NewCall(
					"_==_",
					NewIdentifier("c"),
					NewConstant("C"),
				),
				NewCall(
					"_==_",
					NewIdentifier("d"),
					NewConstant("D"),
				),
				NewCall(
					"_==_",
					NewIdentifier("e"),
					NewConstant("E"),
				),
			},
			false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			expected := tt.output
			actual, err := Parse(tt.input)
			if tt.hasError {
				if err == nil {
					t.Errorf("expected error to not be nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %s", err)
				}
			}
			if diff := cmp.Diff(expected, actual); diff != "" {
				t.Errorf("unexpected diff: %s", diff)
			}
		})
	}
}
