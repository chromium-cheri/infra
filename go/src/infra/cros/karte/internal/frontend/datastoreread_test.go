// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"testing"

	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/gae/service/datastore"
)

// TestReadActionEntityFromEmptyDatastore check that a read from a consistent datastore with
// nothing in it consistently produces no action entities.
func TestReadActionEntityFromEmptyDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	entities, tok, err := GetActionEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 0 {
		t.Errorf("unexpected entities: %v", entities)
	}
	if tok != "" {
		t.Errorf("expected tok to be empty not %s", tok)
	}
}

// TestReadObservationEntityFromEmptyDatastore check that a read from a consistent datastore with
// nothing in it consistently produces no observation entities.
func TestReadObservationEntityFromEmptyDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	entities, tok, err := GetObservationEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 0 {
		t.Errorf("unexpected entities: %v", entities)
	}
	if tok != "" {
		t.Errorf("expected tok to be empty not %s", tok)
	}
}

// TestReadSingleActionEntityFromDatastore tests putting a single action entity into datastore
// and then reading it back out.
func TestReadSingleActionEntityFromDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	if err := PutActionEntities(ctx, &ActionEntity{
		ID: "hi",
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	entities, _, err := GetActionEntities(ctx, 100, "")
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
	if err := PutObservationEntities(ctx, &ObservationEntity{
		ID: "hi",
	}); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	entities, _, err := GetObservationEntities(ctx, 100, "")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(entities) != 1 {
		t.Errorf("unexpected entities: %v", entities)
	}
}

// TestReadActionEntitiesFromDatastoreOneAtAtime reads several action entities out of datastore one at a time
// using pagination.
func TestReadActionEntitiesFromDatastoreOneAtAtime(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	if err := PutActionEntities(
		ctx,
		&ActionEntity{
			ID: "entity1",
		},
		&ActionEntity{
			ID: "entity2",
		},
	); err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	// extract first actionentity
	var resultTok string
	{
		entities, tok, err := GetActionEntities(ctx, 1, "")
		resultTok = tok
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}
		if len(entities) != 1 {
			t.Errorf("unexpected entities: %v", entities)
		}
		if tok == "" {
			t.Errorf("token should not be empty!")
		}
	}
	// extract second actionentity
	{
		entities, tok, err := GetActionEntities(ctx, 1, resultTok)
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}
		if len(entities) != 1 {
			t.Errorf("unexpected entities: %v", entities)
		}
		// Even though there are no further entities to extract,
		// we haven't observed the end of the query yet and therefore
		// should not see an end token.
		if tok == "" {
			t.Errorf("unexpected token: %q", tok)
		}
	}
}
