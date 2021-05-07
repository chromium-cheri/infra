// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"
	kartepb "infra/cros/karte/api"

	"go.chromium.org/luci/gae/service/datastore"
)

// ActionKind is the kind of an action
const ActionKind = "ActionKind"

// ObservationKind is the kind of an observation.
const ObservationKind = "ObservationKind"

// ActionEntity is the datastore entitiy for actions.
type ActionEntity struct {
	_kind string `gae:"$kind,ActionKind"`
	ID    string `gae:"$id"`
}

// ObservationEntity is the datastore entity for observations.
type ObservationEntity struct {
	_kind string `gae:"$kind,ObservationKind"`
	ID    string `gae:"$id"`
}

// QueryParams is a struct containing the token and maximum number of items
// for a datastore query.
type QueryParams struct {
	PageToken string
	Limit     int
}

// ActionEntitiesResult is a struct of action entities together with a pagetoken
// indicating the next result.
type ActionEntitiesResult struct {
	PageToken string
	Entities  []*ActionEntity
}

// ObservationEntitiesResult is a struct of observation entities together with a pagetoken
// indicating the next result.
type ObservationEntitiesResult struct {
	PageToken string
	Entities  []*ObservationEntity
}

// ConvertActionEntityToAction converts a datastore action entity to an action proto.
func ConvertActionEntityToAction(e *ActionEntity) *kartepb.Action {
	if e == nil {
		panic("action entity cannot be nil")
	}
	return &kartepb.Action{
		Name: e.ID,
	}
}

// ConvertObservationEntityToObservation converts a datastore observation entity to an observation proto.
func ConvertObservationEntityToObservation(e *ObservationEntity) *kartepb.Observation {
	if e == nil {
		panic("invalid observation")
	}
	return &kartepb.Observation{}
}

// GetActionEntities reads off all action entities from datastore.
func GetActionEntities(ctx context.Context, p QueryParams) (*ActionEntitiesResult, error) {
	var entities []*ActionEntity
	var nextToken string
	query := datastore.NewQuery(ActionKind).Limit(int32(p.Limit))
	if p.PageToken != "" {
		cursor, err := datastore.DecodeCursor(ctx, p.PageToken)
		if err != nil {
			return nil, fmt.Errorf("Bad cursor %q: %s", p.PageToken, err)
		}
		query = query.Start(cursor)
	}
	err := datastore.Run(ctx, query, func(ent *ActionEntity, cb datastore.CursorCB) error {
		entities = append(entities, ent)
		if len(entities) >= p.Limit {
			tok, err := cb()
			if err != nil {
				return err
			}
			nextToken = tok.String()
			return datastore.Stop
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ActionEntitiesResult{nextToken, entities}, nil
}

// GetObservationEntities reads off all action entities from datastore.
// A limit of zero means that no limit is applied.
func GetObservationEntities(ctx context.Context, p QueryParams) (*ObservationEntitiesResult, error) {
	var entities []*ObservationEntity
	var nextToken string
	if p.Limit < 0 {
		return nil, fmt.Errorf("limit cannot be negative: %d", p.Limit)
	}
	query := datastore.NewQuery(ObservationKind).Limit(int32(p.Limit))
	if p.PageToken != "" {
		cursor, err := datastore.DecodeCursor(ctx, p.PageToken)
		if err != nil {
			return nil, fmt.Errorf("Bad cursor %q: %s", p.PageToken, err)
		}
		query = query.Start(cursor)
	}
	err := datastore.Run(ctx, query, func(ent *ObservationEntity, cb datastore.CursorCB) error {
		entities = append(entities, ent)
		if len(entities) >= p.Limit {
			tok, err := cb()
			if err != nil {
				return err
			}
			nextToken = tok.String()
			return datastore.Stop
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &ObservationEntitiesResult{nextToken, entities}, nil
}

// PutActionEntities writes action entities to datastore.
func PutActionEntities(ctx context.Context, entities ...*ActionEntity) error {
	return datastore.Put(ctx, entities)
}

// PutObservationEntities writes multiple observation entites to datastore.
func PutObservationEntities(ctx context.Context, entities ...*ObservationEntity) error {
	return datastore.Put(ctx, entities)
}
