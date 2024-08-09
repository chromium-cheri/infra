// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tests

import (
	"context"
	"testing"

	"go.chromium.org/luci/server/servertest"
)

// TestEmptyServer verifies a empty LUCI server can start.
//
// It is testing go.mod dependencies are in consistent state. This was added
// because OpenTelemetry packages are often needs to be updated in tandem.
// Updating them one-by-one may result in errors when starting servers.
//
// See https://github.com/open-telemetry/opentelemetry-go/issues/2341
func TestEmptyServer(t *testing.T) {
	srv, err := servertest.RunServer(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	srv.Shutdown()
}
