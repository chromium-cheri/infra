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
	res, err := GetActionEntities(ctx, QueryParams{"", 100})
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(res.Entities) != 0 {
		t.Errorf("unexpected entities: %v", res.Entities)
	}
	if res.PageToken != "" {
		t.Errorf("expected tok to be empty not %s", res.PageToken)
	}
}

// TestReadObservationEntityFromEmptyDatastore check that a read from a consistent datastore with
// nothing in it consistently produces no observation entities.
func TestReadObservationEntityFromEmptyDatastore(t *testing.T) {
	t.Parallel()
	ctx := gaetesting.TestingContext()
	datastore.GetTestable(ctx).Consistent(true)
	res, err := GetObservationEntities(ctx, QueryParams{"", 100})
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(res.Entities) != 0 {
		t.Errorf("unexpected entities: %v", res.Entities)
	}
	if res.PageToken != "" {
		t.Errorf("expected tok to be empty not %s", res.PageToken)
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
	res, err := GetActionEntities(ctx, QueryParams{"", 100})
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(res.Entities) != 1 {
		t.Errorf("unexpected entities: %v", res.Entities)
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
	res, err := GetObservationEntities(ctx, QueryParams{"", 100})
	if err != nil {
		t.Errorf("unexpected error: %s", err)
	}
	if len(res.Entities) != 1 {
		t.Errorf("unexpected entities: %v", res.Entities)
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
		res, err := GetActionEntities(ctx, QueryParams{"", 1})
		resultTok = res.PageToken
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}
		if len(res.Entities) != 1 {
			t.Errorf("unexpected entities: %v", res.Entities)
		}
		if res.PageToken == "" {
			t.Errorf("token should not be empty!")
		}
	}
	// extract second actionentity
	{
		res, err := GetActionEntities(ctx, QueryParams{resultTok, 10})
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}
		if len(res.Entities) != 1 {
			t.Errorf("unexpected entities: %v", res.Entities)
		}
		// Even though there are no further entities to extract,
		// we haven't observed the end of the query yet and therefore
		// should not see an end token.
		if res.PageToken != "" {
			t.Errorf("unexpected token: %q", res.PageToken)
		}
	}
}
