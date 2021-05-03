// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"testing"

	kartepb "infra/cros/karte/api"
)

// TestListActions tests that ListActions errors.
func TestListActions(t *testing.T) {
	t.Parallel()
	k := NewKarteFrontend()
	ctx := context.Background()
	resp, err := k.ListActions(ctx, &kartepb.ListActionsRequest{})
	if resp != nil {
		t.Errorf("expected resp to be nil")
	}
	if err == nil {
		t.Errorf("expected error to not be nil")
	}
}

// TestListObservations tests that ListObservations errors.
func TestListObservations(t *testing.T) {
	t.Parallel()
	k := NewKarteFrontend()
	ctx := context.Background()
	resp, err := k.ListObservations(ctx, &kartepb.ListObservationsRequest{})
	if resp != nil {
		t.Errorf("expected resp to be nil")
	}
	if err == nil {
		t.Errorf("expected error to not be nil")
	}
}
