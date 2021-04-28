// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"
)

// Test that creating a loader succeeds and reading
// fails with an invalid path.
func TestLoaderSmokeTest(t *testing.T) {
	t.Parallel()
	l := NewLoader("")
	if l == nil {
		t.Errorf("creating loader from empty file should not fail")
	}
	cfg, err := l.Config()
	if err == nil {
		t.Errorf("expected error to be non-nil")
	}
	if cfg != nil {
		t.Errorf("expected cfg to be nil not %v", cfg)
	}
}

// Test that an attempted read from a well-formed config results
// in getting the same config back.
func TestLoaderGoodConfig(t *testing.T) {
	t.Parallel()
	realConfig := &Config{
		Karte: &Karte{},
	}
	l := NewLoader("")
	l.lastGood = realConfig
	cfg, err := l.Config()
	if err != nil {
		t.Errorf("expected error to be nil not %v", err)
	}
	if diff := cmp.Diff(realConfig, cfg, protocmp.Transform()); diff != "" {
		t.Errorf("l.Config() returned unexpected diff (-want +got): %s", diff)
	}
}
