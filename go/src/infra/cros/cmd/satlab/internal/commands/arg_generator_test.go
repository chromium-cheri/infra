// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestToCommand(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		input  *CommandWithFlags
		output []string
	}{
		{
			"full example",
			&CommandWithFlags{
				Commands: []string{"a", "b", "c"},
				Flags: map[string]*Entry{
					"d": &Entry{"e"},
					"f": nil,
					"g": &Entry{"h"},
				},
				PositionalArgs: []string{"i", "j", "k"},
			},
			[]string{"a", "b", "c", "-d", "e", "-f", "-g", "h", "i", "j", "k"},
		},
		{
			"single positional param",
			&CommandWithFlags{
				Commands: []string{"a"},
				Flags: map[string]*Entry{
					"b": nil,
				},
			},
			[]string{"a", "-b"},
		},
	}

	for _, tt := range cases {
		name := tt.name
		actual := tt.output
		expected := tt.input.ToCommand()
		if diff := cmp.Diff(expected, actual); diff != "" {
			t.Errorf("subtest %s: unexpected diff: %s", name, diff)
		}
	}
}

func TestApplyFlagFilter(t *testing.T) {
	t.Parallel()
	expected := []string{"a", "b", "c", "-f", "i", "j", "k"}
	actual := (&CommandWithFlags{
		Commands: []string{"a", "b", "c"},
		Flags: map[string]*Entry{
			"d": &Entry{"e"},
			"f": nil,
			"g": &Entry{"h"},
		},
		PositionalArgs: []string{"i", "j", "k"},
	}).ApplyFlagFilter(
		false,
		map[string]bool{
			"f": true,
		},
	).ToCommand()
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}
