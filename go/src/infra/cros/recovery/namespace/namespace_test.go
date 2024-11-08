// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package namespace

import (
	"context"
	"testing"
)

func TestIsPartner(t *testing.T) {
	// Test cases for TestDUTPlans
	var cases = []struct {
		name      string
		isPartner bool
	}{
		{"os", false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			c := Set(ctx, tc.name)
			if IsPartner(c) != tc.isPartner {
				if tc.isPartner {
					t.Errorf("%q -> namespace expected to be partner but not detected", tc.name)
				} else {
					t.Errorf("%q -> namespace is not expected to be partner but detected", tc.name)
				}
			}
		})
	}
}
