// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shivas

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

// TestAddFlag tests adding a new flag to a simple flag group.
func TestAddFlag(t *testing.T) {
	t.Parallel()
	g := newSimpleFlagGroup()
	g.addFlag("foo", "")
	g.addFlag("bar", "e")
	expected := map[string][]string{
		"bar": {"e"},
	}
	actual := g.flags
	if diff := cmp.Diff(expected, actual); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}
