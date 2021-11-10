// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package idstrategy

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// TestMakeRawID tests that MakeRawID makes an ID.
func TestMakeRawID(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		in     time.Time
		suffix string
		out    string
	}{
		{
			name:   "good ID",
			in:     time.Unix(1, 2),
			suffix: "fdc7abc4-3140-46ed-9446-4d3a826c045e",
			out:    "001-000000000000000000001-0000000002-fdc7abc4-3140-46ed-9446-4d3a826c045e",
		},
		{
			name:   "no suffix",
			in:     time.Unix(1, 2),
			suffix: "",
			out:    "",
		},
	}

	for _, tt := range cases {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			id, err := makeRawID(tt.in, tt.suffix)
			if tt.out != "" {
				if err != nil {
					t.Errorf("unexpected error: %s", err)
				}
				if diff := cmp.Diff(id, tt.out); diff != "" {
					t.Errorf("(-want +got): %s", diff)
				}
			} else {
				if err == nil {
					t.Errorf("test should have failed")
				}
			}
		})
	}
}

// TestUsingForgedStrategyKeyShouldFail tests that we can't overrule the strategy key with a fake key that resembles it.
func TestUsingForgedStrategyKeyShouldFail(t *testing.T) {
	oldStrategy := NewNaive()
	newStrategy := NewNaive()
	if oldStrategy == newStrategy {
		panic("old and new strategies must have different addresses!")
	}

	ctx := context.Background()
	ctx = Use(ctx, oldStrategy)
	forgedKey := func(s string) *key { return (*key)(&s) }("strategy key")
	ctx = context.WithValue(ctx, forgedKey, newStrategy)

	expected := oldStrategy
	actual := Get(ctx)

	if expected == actual {
		// Do nothing. Test successful.
	} else {
		t.Errorf("was unexpectedly able to replace strategy with a forged key")
	}
}
