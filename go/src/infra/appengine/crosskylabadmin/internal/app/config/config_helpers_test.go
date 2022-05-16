// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
)

// TestMatches tests that matches returns whether a string
// matches a pattern.
func TestMatches(t *testing.T) {
	cases := []struct {
		name     string
		pattern  string
		hostname string
		out      bool
		ok       bool
	}{
		{
			name:     "empty string",
			pattern:  "",
			hostname: "a",
			out:      false,
			ok:       false,
		},
		{
			name:     "trivial match",
			pattern:  "^a",
			hostname: "a",
			out:      true,
			ok:       true,
		},
	}

	for _, tt := range cases {
		out, e := matches(tt.pattern, tt.hostname)
		ok := e == nil
		if diff := cmp.Diff(tt.out, out); diff != "" {
			t.Errorf("unexpected diff (-want +got): %s", diff)
		}
		if diff := cmp.Diff(tt.ok, ok); diff != "" {
			t.Errorf("unexpected diff (-want +got): %s", diff)
		}
	}
}

// TestComputePermilleData tests ComputePermilleData and getLastMatch.
func TestComputePermilleData(t *testing.T) {
	cases := []struct {
		name     string
		config   *RolloutConfig
		hostname string
		out      *PermilleData
		ok       bool
	}{
		{
			name:     "empty config",
			config:   nil,
			hostname: "a",
			out:      nil,
			ok:       false,
		},
		{
			name: "fallback",
			config: &RolloutConfig{
				Enable: true,
				Pattern: []*RolloutConfig_Pattern{
					&RolloutConfig_Pattern{
						Pattern:        "^a",
						ProdPermille:   100,
						LatestPermille: 200,
					},
				},
			},
			hostname: "a",
			out: &PermilleData{
				Source: "^a",
				Prod:   100,
				Latest: 200,
			},
			ok: true,
		},
	}

	for _, tt := range cases {
		out, e := tt.config.getLastMatch(tt.hostname)
		ok := e == nil
		if diff := cmp.Diff(tt.out, out, protocmp.Transform()); diff != "" {
			t.Errorf("unexpected diff (-want +got): %s", diff)
		}
		if diff := cmp.Diff(tt.ok, ok); diff != "" {
			t.Errorf("unexpected diff (-want +got): %s", diff)
		}
	}
}
