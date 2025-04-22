// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"testing"

	testapi "go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/recovery/logger"
)

func TestCheckLeaseAlreadyExpired(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	lg := logger.NewLogger()

	var overrideDMClient testapi.DeviceLeaseServiceClient

	if err := checkLeaseAlreadyExpired(ctx, lg, "", "", overrideDMClient); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
