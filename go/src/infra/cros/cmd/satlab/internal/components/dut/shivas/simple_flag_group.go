// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package shivas

//. A simple flag group is a group of unary flags.
type simpleFlagGroup struct {
	flags map[string][]string
}

// NewSimpleFlagGroup creates an empty simple flag group with no content.
func newSimpleFlagGroup() *simpleFlagGroup {
	return &simpleFlagGroup{
		flags: make(map[string][]string),
	}
}

// AddFlag adds a unary flag to the simple flag group in question if the value
// is nonzero.
func (g *simpleFlagGroup) addFlag(key string, value string) *simpleFlagGroup {
	if key != "" && value != "" {
		g.flags[key] = []string{value}
	}
	return g
}
