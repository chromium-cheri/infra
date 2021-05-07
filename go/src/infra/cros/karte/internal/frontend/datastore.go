// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"errors"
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
	Proto []byte `gae:"proto"`
}

// ObservationEntity is the datastore entity for observations.
type ObservationEntity struct {
	_kind string `gae:"$kind,ObservationKind"`
	ID    string `gae:"$id"`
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

// ConvertActionEntitiesToActions converts a slice of datastore action entities to a slice of action protos.
func ConvertActionEntitiesToActions(es ...*ActionEntity) []*kartepb.Action {
	var actions []*kartepb.Action
	for _, e := range es {
		actions = append(actions, ConvertActionEntityToAction(e))
	}
	return actions
}

// ConvertObservationEntityToObservation converts a datastore observation entity to an observation proto.
func ConvertObservationEntityToObservation(e *ObservationEntity) *kartepb.Observation {
	if e == nil {
		return nil
	}
	return &kartepb.Observation{}
}

// ConvertObservationEntitiesToObservations converts a slice of datastore observation entities to a slice of observation protos.
func ConvertObservationEntitiesToObservations(es ...*ObservationEntity) []*kartepb.Observation {
	var observations []*kartepb.Observation
	for _, e := range es {
		observations = append(observations, ConvertObservationEntityToObservation(e))
	}
	return observations
}

// GetActionEntities reads off all action entities from datastore.
func GetActionEntities(ctx context.Context, limit int32, pageToken string) ([]*ActionEntity, string, error) {
	var entities []*ActionEntity
	var nextToken string
	if limit < 0 {
		return nil, "", fmt.Errorf("limit cannot be negative: %d", limit)
	}
	query := datastore.NewQuery(ActionKind).Limit(limit)
	if pageToken != "" {
		cursor, err := datastore.DecodeCursor(ctx, pageToken)
		if err != nil {
			return nil, "", fmt.Errorf("Bad cursor %q: %s", pageToken, err)
		}
		query = query.Start(cursor)
	}
	err := datastore.Run(ctx, query, func(ent *ActionEntity, cb datastore.CursorCB) error {
		entities = append(entities, ent)
		if len(entities) >= int(limit) {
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
		return nil, "", err
	}
	return entities, nextToken, nil
}

// GetObservationEntities reads off all action entities from datastore.
// A limit of zero means that no limit is applied.
func GetObservationEntities(ctx context.Context, items int32, pageToken string) ([]*ObservationEntity, string, error) {
	var entities []*ObservationEntity
	var nextToken string
	query := datastore.NewQuery(ObservationKind).Limit(items)
	if pageToken != "" {
		cursor, err := datastore.DecodeCursor(ctx, pageToken)
		if err != nil {
			return nil, "", fmt.Errorf("Bad cursor %q: %s", pageToken, err)
		}
		query = query.Start(cursor)
	}
	err := datastore.Run(ctx, query, func(ent *ObservationEntity, cb datastore.CursorCB) error {
		entities = append(entities, ent)
		if len(entities) >= int(items) {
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
		return nil, "", err
	}
	return entities, nextToken, nil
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
	return datastore.Put(ctx, entities)
}
