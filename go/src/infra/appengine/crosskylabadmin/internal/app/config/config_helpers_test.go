// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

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
