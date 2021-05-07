// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"errors"
	"fmt"

	"go.chromium.org/luci/gae/service/datastore"
)

// ActionKind is the kind of an action
const ActionKind = "ActionKind"

// ObservationKind is the kind of an observation.
const ObservationKind = "ObservationKind"

// EmptyPageToken is a dedicated page token indicating that a query should start
// from the beginning.
const EmptyPageToken = "Empty Page Token -- 84ede707-3741-401e-bc84-10503753deb5"

// GetActionEntities reads off all action entities from datastore.
// A limit of zero means that no limit is applied.
func GetActionEntities(ctx context.Context, limit int32) ([]*ActionEntity, error) {
	if limit < 0 {
		return nil, fmt.Errorf("limit cannot be negative: %d", limit)
	}
	query := datastore.NewQuery(ActionKind).Limit(limit)
	if query == nil {
		return nil, errors.New("failed to construct query")
	}
	var entities []*ActionEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}

// GetObservationEntities reads off all action entities from datastore.
func GetObservationEntities(ctx context.Context, items int32, pageToken string) ([]*ObservationEntity, error) {
	query := datastore.NewQuery(ObservationKind).Limit(items)
	if query == nil {
		return nil, errors.New("failed to construct query")
	}
	var entities []*ObservationEntity
	if err := datastore.GetAll(ctx, query, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}

// PutActionEntities writes action entities to datastore.
func PutActionEntities(ctx context.Context, entities ...*ActionEntity) error {
	return datastore.Put(ctx, entities)
}

// PutObservationEntity writes an observation entity to datastore.
func PutObservationEntity(ctx context.Context, entity *ObservationEntity) error {
	if entity == nil {
		return errors.New("PutObservation: cannot put nil entity")
	}
	return datastore.Put(ctx, entity)
}

// PutObservationEntities writes multiple observation entites to datastore.
func PutObservationEntities(ctx context.Context, entities ...*ActionEntity) error {
	if len(entities) == 0 {
		return fmt.Errorf("PutObservations: cannot put nil entity")
	}
	return datastore.Put(ctx, entities)
}
