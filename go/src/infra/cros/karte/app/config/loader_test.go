// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"testing"
	"time"

	"github.com/golang/protobuf/ptypes"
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
	cfg, err := l.Load()
	if cfg != nil {
		t.Errorf("expected cfg to be nil not %v", cfg)
	}
	if err == nil {
		t.Errorf("expected err to not be nil")
	}
	cfg, err = l.Config()
	if cfg != nil {
		t.Errorf("expected cfg to be nil not %v", cfg)
	}
	if err == nil {
		t.Errorf("expected err to not be nil")
	}
}

// Test that an attempted read from an ill-typed last known good
// config value results in an error but not a panic.
func TestLoaderBadConfig(t *testing.T) {
	t.Parallel()
	l := NewLoader("").(*loaderImpl)
	l.lastGood.Store(7)
	cfg, err := l.Config()
	if cfg != nil {
		t.Errorf("expected cfg to be nil not %v", cfg)
	}
	if err == nil {
		t.Errorf("expected err to not be nil")
	}
}

// Test that an attempted read from a well-formed config results
// in getting the same config back.
func TestLoaderGoodConfig(t *testing.T) {
	t.Parallel()
	realConfig := &Config{
		Karte: &Karte{
			HandlerTimeout: ptypes.DurationProto(time.Duration(10)),
		},
	}
	l := NewLoader("").(*loaderImpl)
	l.lastGood.Store(realConfig)
	cfg, err := l.Config()
	if err != nil {
		t.Errorf("expected error to be nil not %v", err)
	}
	if diff := cmp.Diff(realConfig, cfg, protocmp.Transform()); diff != "" {
		t.Errorf("l.Config() returned unexpected diff (-want +got): %s", diff)
	}
}
