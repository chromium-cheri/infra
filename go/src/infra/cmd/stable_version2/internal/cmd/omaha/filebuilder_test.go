// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package omaha

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type errpred func(e error) bool

func noError(e error) bool {
	return e == nil
}

func hasSubstr(msg string) errpred {
	return func(e error) bool {
		if e == nil {
			return false
		}
		return strings.Contains(e.Error(), msg)
	}
}

func TestBestVersion(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		in    *boardVersionMap
		model string
		out   string
		f     errpred
	}{
		{
			name: "both versions same",
			in: &boardVersionMap{
				omahaVersion:    "R85-13310.41.0",
				oldBoardVersion: "R85-13310.41.0",
			},
			model: "nami",
			out:   "R85-13310.41.0",
			f:     noError,
		},
		{
			name: "omaha verion newer",
			in: &boardVersionMap{
				omahaVersion:    "R85-13310.48.0",
				oldBoardVersion: "R85-13310.41.0",
			},
			model: "nami",
			out:   "R85-13310.48.0",
			f:     noError,
		},
		{
			name: "so-called old verion newer",
			in: &boardVersionMap{
				omahaVersion:    "R85-13310.41.0",
				oldBoardVersion: "R85-13310.91.0",
			},
			model: "nami",
			out:   "R85-13310.91.0",
			f:     noError,
		},
		{
			name: "new version in map",
			in: &boardVersionMap{
				omahaVersion: "R85-13310.41.0",
				oldModelMap:  map[string]string{"nami": "R85-13310.97.0"},
			},
			model: "nami",
			out:   "R85-13310.97.0",
			f:     noError,
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out, e := tt.in.bestVersion(tt.model)

			diff := cmp.Diff(tt.out, out)
			if diff != "" {
				msg := fmt.Sprintf("uuid (%s): unexpected diff (%s)", tt.name, diff)
				t.Errorf(msg)
			}

			if !tt.f(e) {
				t.Errorf("unexpected error: %#v", e)
			}
		})
	}
}

func TestAllCrosVersions(t *testing.T) {

	cases := []struct {
		name string
		in   *boardVersionMap
		out  map[string]bool
	}{
		{
			"empty",
			&boardVersionMap{},
			map[string]bool{},
		},
		{
			"just omaha version",
			&boardVersionMap{
				omahaVersion: "a",
			},
			map[string]bool{"a": true},
		},
		{
			"just old version",
			&boardVersionMap{
				oldBoardVersion: "a",
			},
			map[string]bool{"a": true},
		},
		{
			"duplicate omaha old board version",
			&boardVersionMap{
				omahaVersion:    "a",
				oldBoardVersion: "a",
			},
			map[string]bool{"a": true},
		},
		{
			"singleton oldBoardVersion",
			&boardVersionMap{
				oldModelMap: map[string]string{
					"k": "v",
				},
			},
			map[string]bool{"v": true},
		},
		{
			"duplicate oldBoardVersion",
			&boardVersionMap{
				oldModelMap: map[string]string{
					"a": "v",
					"b": "v",
				},
			},
			map[string]bool{"v": true},
		},
	}

	t.Parallel()
	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out := tt.in.allCrosVersions()

			diff := cmp.Diff(tt.out, out)
			if diff != "" {
				msg := fmt.Sprintf("uuid (%s): unexpected diff (%s)", tt.name, diff)
				t.Errorf(msg)
			}
		})
	}
}
