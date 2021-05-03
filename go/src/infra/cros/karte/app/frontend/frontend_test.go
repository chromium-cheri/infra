// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/gae/service/datastore"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/google/go-cmp/cmp"

	kartepb "infra/cros/karte/api"
	"infra/cros/karte/app/datastorewrite"
	"infra/cros/karte/app/types"
)

// TestListActions tests that ListActions errors.
func TestListActions(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	if err := datastorewrite.PutActionEntities(ctx, &types.ActionEntity{
		ID: "FAKE-ACTION-ID",
	}); err != nil {
		t.Errorf("failed to set up: %s", err)
	}
	k := NewKarteFrontend()
	expectedResponse := &kartepb.ListActionsResponse{
		Actions: []*kartepb.Action{
			{
				Name: "FAKE-ACTION-ID",
			},
		},
	}
	resp, err := k.ListActions(ctx, &kartepb.ListActionsRequest{})
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if resp == nil {
		t.Errorf("resp should not be nil")
	}
	if resp.GetActions() == nil {
		t.Errorf("Actions should not be nil")
	}
	if len(resp.GetActions()) != 1 {
		t.Errorf("expected length of actions to be 1 not %d", len(resp.GetActions()))
	}
	if diff := cmp.Diff(expectedResponse, resp, protocmp.Transform()); diff != "" {
		t.Errorf("unexpected diff: %s", diff)
	}
}

// TestListObservations tests that ListObservations errors.
func TestListObservations(t *testing.T) {
	t.Parallel()
	k := NewKarteFrontend()
	ctx := context.Background()
	datastore.GetTestable(ctx).Consistent(true)
	resp, err := k.ListObservations(ctx, &kartepb.ListObservationsRequest{})
	if resp != nil {
		t.Errorf("expected resp to be nil")
	}
	if err == nil {
		t.Errorf("expected error to not be nil")
	}
}
