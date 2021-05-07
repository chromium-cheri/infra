// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package datastoreread

import (
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/gae/service/datastore"

	"infra/cros/karte/internal/datastorewrite"
	"infra/cros/karte/internal/types"
)

// TestReadActionEntityFromEmptyDatastore check that a read from a consistent datastore with
// nothing in it consistently produces no action entities.
func TestReadActionEntityFromEmptyDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	entities, err := ActionEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 0 {
		t.Errorf("unexpected entities: %v", entities)
	}
}

// TestReadObservationEntityFromEmptyDatastore check that a read from a consistent datastore with
// nothing in it consistently produces no observation entities.
func TestReadObservationEntityFromEmptyDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	entities, err := ObservationEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 0 {
		t.Errorf("unexpected entities: %v", entities)
	}
}

// TestReadSingleActionEntityFromDatastore tests putting a single action entity into datastore
// and then reading it back out.
func TestReadSingleActionEntityFromDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	if err := datastorewrite.PutActionEntity(ctx, &types.ActionEntity{
		ID: "hi",
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	entities, err := ActionEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 1 {
		t.Errorf("unexpected entities: %v", entities)
	}
}

// TestReadSingleObservationEntityFromDatastore tests putting a single observation entity into datastore
// and then reading it back out.
func TestReadSingleObservationEntityFromDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	if err := datastorewrite.PutObservationEntity(ctx, &types.ObservationEntity{
		ID: "hi",
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	entities, err := ObservationEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 1 {
		t.Errorf("unexpected entities: %v", entities)
	}
}
