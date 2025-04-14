// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build linux && (integration || e2e)

// Package e2e_test runs the service via docker compose and executes end to end
// or integration tests.
package e2e_test

import (
	"testing"
)

func TestAddMachine(t *testing.T) {
	t.Parallel()
	c, out, err := ufsEnv.shivas("browser", "add", "machine", "-name", "machine1", "-zone", "sfo36_browser")
	t.Logf("Add machine: code %d, output: %s", c, out)
	if err != nil {
		t.Errorf("add machine: %s", err)
	}
	c, out, err = ufsEnv.shivas("browser", "get", "machine")
	t.Logf("Verify added machine: code %d, output: %s", c, out)
	if err != nil {
		t.Errorf("get machine: %s", err)
	}
}
